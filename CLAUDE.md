# marc

A Go command that turns Markdown into a PDF: pandoc makes HTML with the user's template, headless Chromium prints it.

- First thing in a fresh clone or worktree: `mise trust && mise run init`.
- `mise tasks` lists the commands. Before a commit: `mise run check`.
- `docs/architecture.md`: how a PDF is made, how `-u` works, what is in which file.
- `docs/deviations.md`: where this project differs from the standard, and why.
- `docs/superpowers/`: the design and plan of the first version, kept as history.

## Special here

- Templates and settings belong to the user, in `~/.config/marc/`, and never go into this repository. The exceptions are the starter files `cmd/marc/template.html` and `cmd/marc/config.example.toml`, which marc writes there on its first run.
- One package from outside, `github.com/BurntSushi/toml`. Ask before adding another.
- After a change to the output, run `mise run build:example`: it renders the example and the picture in the README again.
- `skills/marc/SKILL.md` is for the users of marc. Change it together with the options in `cmd/marc/main.go`.
