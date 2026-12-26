# Deviations from the standard

**R6 Default stack.**
Instead: Go.
Reason: marc is a command that others install. In Go it is a single small file without a runtime, and the existing program works; a rebuild would bring its users nothing.
Ends: permanent
Approved: 2026-12-26

**R7 One formatter and one linter per language.**
Instead: djLint formats and checks one HTML file, `cmd/marc/template.html`. Prettier formats the others.
Reason: it is a pandoc template, not plain HTML. Prettier stops at pandoc's placeholders with a syntax error, djLint does not.
Ends: permanent
Approved: 2026-12-26

**R14 Licence.**
Instead: MIT, not the default PolyForm Noncommercial.
Reason: marc should spread. Lists and communities for command line tools expect an open source licence.
Ends: permanent
Approved: 2026-12-26
