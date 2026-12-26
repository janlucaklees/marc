# How marc works

## From Markdown to PDF

1. `preprocess.go` turns `\newpage` into a page break pandoc understands and takes the first `# ` heading as the title.
2. pandoc turns the text into one HTML file with everything embedded, using the chosen template. It runs in the folder of the input file, so that relative paths to pictures work.
3. Chromium prints that HTML to a PDF, without a window.

`render.go` runs these steps in a temporary folder and moves the finished PDF to its place.

## Without pages (`-u`)

Chromium has no option for the size of a page, but it follows the size the CSS asks for (`@page`). So marc loads the document once, measures its height, writes that height into the CSS and prints (`unpaged.go`).

- The look is the template's design for the screen. Chromium prints with the rules for print, so marc changes the `@media` rules in the HTML: those for the screen always apply, those for print never.
- Both passes must have the same layout, or the end of the text lands on a second page. So the few rules marc adds go into both: a width of 900 pixels, wrapped lines of code, and a body that is never stretched to the height of the window.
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
| `unpaged.go`               | The CSS and the measuring for `-u`                         |
| `preprocess.go`            | Changes the Markdown before pandoc gets it                 |
| `template.go`              | Finds templates, asks for one, writes the starter template |
| `config.go`                | Finds the settings folder and reads `config.toml`          |
| `binary.go`, `chromium.go` | Find pandoc and the browser                                |
| `paths.go`                 | The name of the PDF when `-o` is missing                   |
| `cli_test.go`              | Tests that build marc and run it like a user               |

## Releases

A commit on `master` reaches `stable` when its tests pass. Then Release Please runs; when it makes a release, the downloads for Linux and macOS are built from `stable` and attached (`.github/workflows/master.yml`).
