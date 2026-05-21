# gloss

A terminal TUI for reading and annotating markdown files — built for the workflow of reviewing
LLM-generated plans and writing feedback directly into the document.

Annotations are written as HTML comments back into the source file. The LLM receives plan and
feedback in one document, co-located, with no correlation problem.

Built on the [Charmbracelet](https://charm.sh) ecosystem (bubbletea, bubbles, lipgloss) —
same renderer quality as [glow](https://github.com/charmbracelet/glow).

---

## Features

- **File picker** — run `gloss` with no arguments to browse all `.md` files recursively
  from the current directory, with fuzzy filtering
- **Source view** — raw markdown with syntax highlighting (headings, lists, code fences,
  annotation markers), line numbers, and a cursor
- **Vim keybindings** — `j/k`, `g/G`, `d/u` half-page, visual line selection with `v`
- **Inline annotations** — press `c` to annotate the current line or a visual selection;
  type your note in the input box at the bottom and confirm with Enter
- **Annotation format** — uses paired HTML comment markers so annotations are invisible
  in rendered markdown but fully readable by an LLM in raw form
- **Annotation navigation** — `]a` / `[a` jump between annotations
- **Atomic saves** — `w` writes via a temp file + rename; no partial writes
- **Help overlay** — press `?` at any time

---

## Installation

Requires Go 1.21+.

```sh
git clone https://github.com/techscene/gloss
cd gloss
make install
```

This installs `gloss` to `~/go/bin/`. Make sure that's in your `PATH`:

```sh
export PATH="$PATH:$HOME/go/bin"
```

Other make targets:

```sh
make build   # build ./gloss locally without installing
make test    # run all tests
make clean   # remove local binary
```

---

## Usage

```sh
# Open the file picker in the current directory
gloss

# Open a specific file directly
gloss path/to/plan.md
```

### File picker

When invoked without arguments, gloss scans the current directory recursively for `.md` files.
Hidden directories are included (useful for `.hermes/plans/` etc). `.git` and `node_modules`
are excluded.

Start typing to fuzzy-filter the list. Press `Enter` to open, `q` to quit.

---

## Keybindings

### Normal mode

| Key       | Action                              |
|-----------|-------------------------------------|
| `j` / `↓` | Move cursor down                    |
| `k` / `↑` | Move cursor up                      |
| `d`       | Half page down                      |
| `u`       | Half page up                        |
| `g`       | Jump to top                         |
| `G`       | Jump to bottom                      |
| `v`       | Enter visual mode                   |
| `c`       | Annotate current line               |
| `]a`      | Jump to next annotation             |
| `[a`      | Jump to previous annotation         |
| `w`       | Save file                           |
| `q`       | Quit (warns if unsaved changes)     |
| `Q`       | Force quit without saving           |
| `ZZ`      | Save and quit                       |
| `?`       | Toggle help overlay                 |

### Visual mode

| Key       | Action                              |
|-----------|-------------------------------------|
| `j` / `k` | Extend selection down / up          |
| `c`       | Annotate selection                  |
| `Esc`     | Cancel, back to normal              |

### Annotate mode

| Key       | Action                              |
|-----------|-------------------------------------|
| type      | Enter annotation text               |
| `Enter`   | Confirm and insert annotation       |
| `Esc`     | Cancel                              |

---

## Annotation format

Annotations are written as paired HTML comment markers wrapping the referenced lines:

```markdown
## Step 2: Deploy services

<!-- ANNOTATION_START -->
- spin up postgres
- run migrations
- start api server
<!-- ANNOTATION_END: migrations need a rollback strategy; api server startup assumes env vars are set — where are they defined? -->

## Step 3: Run smoke tests
```

**Rules:**
- `ANNOTATION_START` and `ANNOTATION_END` are always their own lines
- The annotation text follows `ANNOTATION_END:` on the same line
- Markers are valid HTML comments — invisible in any markdown renderer
- The annotated region is visually highlighted in gloss with an amber background tint
- Multiple annotations in the same file are fully supported; `]a` / `[a` navigate between them

### Why this format

When you feed an annotated plan back to an LLM, it reads the bounded region and its note as
a single coherent block. The structure is unambiguous: the model sees the exact lines you're
commenting on, immediately followed by your feedback. No line numbers to drift, no sidecar
files to correlate.

---

## Workflow

1. Ask an LLM to write a plan as a markdown file
2. Open it with `gloss plan.md`
3. Read through; press `c` on any line to annotate it, or `v` + `j/k` + `c` to annotate
   a range of lines
4. Save with `w`
5. Feed the annotated file back to the LLM: "here is my plan with feedback inline as HTML
   comments — please revise"
6. Repeat until the plan is solid

---

## Project structure

```
gloss/
  cmd/gloss/
    main.go                 # entry point, arg parsing, picker vs viewer routing
  internal/
    annotation/
      annotation.go         # parse annotations, Insert / IsStartMarker / IsEndMarker
    fileio/
      reader.go             # read file to []string
      writer.go             # atomic write via temp + rename
    finder/
      finder.go             # recursive .md file discovery, skips .git / node_modules
    highlight/
      highlight.go          # lipgloss syntax highlighting for raw markdown lines
    picker/
      picker.go             # bubbles/list file picker with fuzzy filter
    ui/
      model.go              # bubbletea model: state, Update, View
      keymap.go             # key binding definitions
      statusbar.go          # bottom status bar (mode, filename, dirty flag, position)
```

---

## Dependencies

| Package | Purpose |
|---------|---------|
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | TUI framework |
| [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles) | textinput, list components |
| [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | Styling and layout |
| [charmbracelet/glamour](https://github.com/charmbracelet/glamour) | Pulled in transitively |

---

## License

MIT
