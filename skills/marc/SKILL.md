---
name: marc
description: Turn Markdown into a PDF in the user's own design with the marc command. Use whenever the user wants a PDF of a text, report, summary, meeting notes or a Markdown file ("make a PDF", "export this as PDF", "send me that as a report"), unless they ask for another tool or layout.
---

# PDFs with marc

marc turns a Markdown file into a PDF with the user's HTML template. The design is the template's job, yours is the text.

1. **Check that it is there:** `marc -h` works and lists `-u`. If not, tell the user it is missing or too old and link <https://github.com/janlucaklees/marc#install>. Don't build the PDF another way without asking.
2. **Write the text** into a Markdown file, with one `# ` heading at the top as the title. Use headings, lists, tables and code blocks. Mermaid diagrams work with the starter template and an internet connection; check in the PDF that they were drawn. No HTML and no styling: it would work against the template. Keep the file, so the user can correct a sentence and run marc again.
3. **Choose the form:**
   - To read on a screen, or when nothing was said: `marc -u report.md`. One long page, nothing is cut in two.
   - To print, or when the user wants pages: `marc report.md`. `\newpage` on a line of its own starts a new page.
4. **Choose the template** only when the user names one: `-t <name>`. They are the folders in `~/.config/marc/templates/` (or `$XDG_CONFIG_HOME/marc/templates/`). Never change a template unless asked to.
5. **Look at the result** before you hand it over, and read what marc printed. If it warns that the page is too long, make it again without `-u` and say so.

`-o <path>` puts the PDF somewhere else; without it, it lies next to the Markdown file. Never use `-i`: it waits for an answer in the terminal.
