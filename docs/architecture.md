# How marc works

## From Markdown to PDF

1. `preprocess.go` takes the first `# ` heading as the title.
2. pandoc turns the text into one HTML file with everything embedded, using the chosen template. It runs in the folder of the input file, so that relative paths to pictures work. For `\newpage`, marc puts a marker into the text first, because pandoc would read the command as TeX. The filter `pagebreak.lua` turns the marker into a page break, except in code.
3. Chromium prints that HTML to a PDF, without a window.

`render.go` runs these steps in a temporary folder and moves the finished PDF to its place.

## Without pages (`-u`)

Here marc steers Chromium through its DevTools protocol (`devtools.go`), because the command line has no options for what is needed: it loads the document, measures its height and prints it onto a page of that size (`unpaged.go`).

- The look is the template's design for the screen, since that is where such a PDF is read. Chromium is told to use it for printing too.
- Measuring and printing must give the same layout, or the end of the text lands on a second page. So the page is as wide as the window, 900 pixels, and `body` is never stretched to the height of the window. Another element with a height in `vh` can still cause a second page.
- When something is wider than the page, the page grows with it and the rest stays where it is.
- Page breaks are switched off, `\newpage` included.
- The PDF format allows pages of up to 14,400 points (200 inches). Above that marc still makes the PDF and prints a warning.

## Which template

1. `-t <name>` takes that template, or fails when it does not exist.
2. `-i` asks.
3. Otherwise `default_template` in `config.toml` decides. Without the file or the key that is `default`; an empty text means "always ask". Without a terminal to ask in, marc fails.

When there is no template at all, marc writes its starter template and a `config.toml` first and uses them (`template.go`, `config.go`).

## Files in `cmd/marc/`

| File                       | What it does                                               |
| -------------------------- | ---------------------------------------------------------- |
| `main.go`                  | Reads the options and puts the parts together              |
| `render.go`                | Runs pandoc and Chromium                                   |
| `unpaged.go`               | Measures and prints the one page of `-u`                   |
| `devtools.go`              | Talks to Chromium for `-u`                                 |
| `pagebreak.lua`            | The pandoc filter for `\newpage`                           |
| `preprocess.go`            | Finds the title and marks the page breaks                  |
| `template.go`              | Finds templates, asks for one, writes the starter template |
| `config.go`                | Finds the settings folder and reads `config.toml`          |
| `binary.go`, `chromium.go` | Find pandoc and the browser                                |
| `paths.go`                 | The name of the PDF when `-o` is missing                   |
| `cli_test.go`              | Tests that build marc and run it like a user               |

## Releases

A commit on `master` reaches `stable` when its tests pass. Then Release Please runs; when it makes a release, the downloads for Linux and macOS are built from `stable` and attached (`.github/workflows/master.yml`).
