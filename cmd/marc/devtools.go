package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// browser is a headless Chromium that marc steers through the DevTools
// protocol. The protocol is JSON over two pipes, each message ended by a zero
// byte, so it needs neither a port nor a library.
type browser struct {
	cmd     *exec.Cmd
	in      io.WriteCloser
	out     *os.File
	reader  *bufio.Reader
	stderr  strings.Builder
	lastID  int
	session string
	events  map[string]bool // the events seen so far
}

// startBrowser starts Chromium with an empty page. It is stopped when ctx
// ends, or by close.
func startBrowser(ctx context.Context, bin, profileDir string) (*browser, error) {
	childIn, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	out, childOut, err := os.Pipe()
	if err != nil {
		_, _ = childIn.Close(), in.Close()
		return nil, err
	}
	b := &browser{in: in, out: out, reader: bufio.NewReader(out), events: map[string]bool{}}
	b.cmd = exec.CommandContext(ctx, bin,
		"--headless",
		"--disable-gpu",
		"--no-sandbox",
		// They would take width from the page while it is measured.
		"--hide-scrollbars",
		"--remote-debugging-pipe",
		"--user-data-dir="+profileDir,
		"about:blank",
	)
	b.cmd.Stderr = &b.stderr
	// A helper that outlives the browser keeps its error output open.
	b.cmd.WaitDelay = 2 * time.Second
	b.cmd.ExtraFiles = []*os.File{childIn, childOut} // Chromium expects 3 and 4
	err = b.cmd.Start()
	_, _ = childIn.Close(), childOut.Close()
	if err != nil {
		_, _ = in.Close(), out.Close()
		return nil, err
	}
	// A browser that is killed can leave helpers behind that keep the pipe
	// open; closing our end is what surely ends a waiting read.
	context.AfterFunc(ctx, func() { _ = out.Close() })

	if err := b.openPage(); err != nil {
		b.close()
		return nil, fmt.Errorf("%w\n%s", err, b.stderr.String())
	}
	return b, nil
}

// openPage opens an empty page, which gets all later commands.
func (b *browser) openPage() error {
	var target struct{ TargetID string }
	if err := b.call("Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		return err
	}
	var attached struct{ SessionID string }
	if err := b.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		return err
	}
	b.session = attached.SessionID
	return nil
}

// close ends the browser and waits until it is gone, so that its profile
// folder can be deleted.
func (b *browser) close() {
	_ = b.call("Browser.close", nil, nil)
	_, _ = b.in.Close(), b.out.Close()
	_ = b.cmd.Wait()
}

type message struct {
	ID     int
	Method string
	Result json.RawMessage
	Error  *struct{ Message string }
}

func (b *browser) read() (message, error) {
	var m message
	raw, err := b.reader.ReadBytes(0)
	if err != nil {
		return m, fmt.Errorf("chromium stopped answering: %w", err)
	}
	if err := json.Unmarshal(raw[:len(raw)-1], &m); err != nil {
		return m, fmt.Errorf("reading chromium's answer: %w", err)
	}
	if m.Method != "" {
		b.events[m.Method] = true
	}
	return m, nil
}

// call sends one command, waits for its answer and decodes it into result,
// unless that is nil.
func (b *browser) call(method string, params map[string]any, result any) error {
	b.lastID++
	command := map[string]any{"id": b.lastID, "method": method}
	if params != nil {
		command["params"] = params
	}
	if b.session != "" && !strings.HasPrefix(method, "Browser.") {
		command["sessionId"] = b.session
	}
	raw, err := json.Marshal(command)
	if err != nil {
		return err
	}
	if _, err := b.in.Write(append(raw, 0)); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	for {
		m, err := b.read()
		if err != nil {
			return fmt.Errorf("%s: %w", method, err)
		}
		if m.ID != b.lastID {
			continue
		}
		if m.Error != nil {
			return fmt.Errorf("%s: %s", method, m.Error.Message)
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(m.Result, result)
	}
}

// waitFor returns once the event has happened, also when it already has.
func (b *browser) waitFor(event string) error {
	for !b.events[event] {
		if _, err := b.read(); err != nil {
			return fmt.Errorf("waiting for %s: %w", event, err)
		}
	}
	return nil
}

// evaluate runs JavaScript in the page, waits for its promise if it returns
// one, and decodes the value into result.
func (b *browser) evaluate(script string, result any) error {
	var answer struct {
		Result           struct{ Value json.RawMessage }
		ExceptionDetails *struct{ Text string }
	}
	err := b.call("Runtime.evaluate", map[string]any{
		"expression": script, "awaitPromise": true, "returnByValue": true,
	}, &answer)
	if err != nil {
		return err
	}
	if answer.ExceptionDetails != nil {
		return fmt.Errorf("script in the page failed: %s", answer.ExceptionDetails.Text)
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(answer.Result.Value, result)
}
