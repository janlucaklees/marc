# marc

Your AI writes the report, marc puts it into your design.

marc is a small command that turns Markdown into a PDF. The look comes from an HTML template that you own, so every report looks the same, no matter who or what wrote the text. With `-u` the PDF gets no pages at all: it is one sheet, as long as the text, and scrolls like a website.

![The same report twice. With pages, the table is cut in two. With marc -u it is one long sheet.](docs/example/comparison.png)

The example: [report.md](docs/example/report.md) and the [PDF without pages](docs/example/report.pdf) made from it.

## Install

marc needs [pandoc](https://pandoc.org/installing.html) (2.19 or newer) and Chromium, Chrome or Brave. It runs on Linux and macOS.

```bash
os=$(uname -s | tr A-Z a-z) arch=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
mkdir -p ~/.local/bin
curl -fsSL "https://github.com/janlucaklees/marc/releases/latest/download/marc_${os}_${arch}.tar.gz" | tar -xz -C ~/.local/bin ./marc
```

`~/.local/bin` has to be on your `PATH`. With Go installed, this works too:

```bash
go install github.com/janlucaklees/marc/cmd/marc@latest
```

## Use

```bash
marc report.md              # report.pdf, on A4 pages
marc -u report.md           # report.pdf, one long page
marc -t letter report.md    # with the template "letter"
marc -i report.md           # asks which template to use
marc -o out.pdf report.md   # another place for the PDF
```

A line with nothing but `\newpage` starts a new page; with `-u` it does nothing. Code gets colours, and the starter template draws Mermaid diagrams.

## Make it your design

The first run puts a starter template into `~/.config/marc/templates/default/template.html`. It is plain HTML and CSS: change fonts, colours and margins, or add your logo. With `-u`, marc uses the design for the screen on a page 900 pixels wide, or wider when a table needs it. Rules for print and `@page` don't count there, so give `body` a padding of its own. `\newpage` needs the rule for `.pagebreak` from the starter template. The words between dollar signs, such as `$body$`, are [pandoc's placeholders](https://pandoc.org/MANUAL.html#templates).

Every folder in `~/.config/marc/templates/` (or `$XDG_CONFIG_HOME/marc/templates/`) with a `template.html` in it is a template of its own. `~/.config/marc/config.toml` sets which one is the default, and where pandoc and the browser are if marc does not find them.

## Let Claude use it

The repository has a small [skill](skills/marc/SKILL.md) for Claude Code. With it, "make a PDF of that" goes through marc and your template instead of a new layout every time.

```bash
mkdir -p ~/.claude/skills/marc
curl -fsSL https://raw.githubusercontent.com/janlucaklees/marc/stable/skills/marc/SKILL.md -o ~/.claude/skills/marc/SKILL.md
```

## Good to know

- **Very long texts:** a PDF page can be 5 metres long at most. Above that, some viewers, Adobe Reader among them, may show it blank. marc warns you; leave out `-u` then.
- **Printing:** a PDF made with `-u` is for the screen. For paper, use normal pages.
- **Internet:** the starter template loads the script for Mermaid diagrams from a public server (jsDelivr) on every run. Without internet, a diagram stays as text. If you don't need diagrams, delete the last two `<script>` blocks from your template.
- **Trust:** marc opens the text in a real browser, and HTML in the Markdown runs there. Don't convert files from people you don't trust.

## Work on it

```bash
mise trust && mise run init
```

`mise tasks` lists everything else, and [docs/architecture.md](docs/architecture.md) explains how it works. AI tools helped to write the code.

## License

[MIT](LICENSE)
