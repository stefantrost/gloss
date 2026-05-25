# gloss

A terminal TUI for reading, editing, and annotating markdown files — built for the workflow of
reviewing LLM-generated plans and writing feedback directly into the document.

Annotations are written as HTML comments back into the source file. The LLM receives plan and
feedback in one document, co-located, with no correlation problem.

Built on the [Charmbracelet](https://charm.sh) ecosystem (bubbletea, bubbles, lipgloss).

---

## Contents

- [Features](#features)
- [Installation](#installation)
- [TUI usage](#tui-usage)
- [Keybindings](#keybindings)
- [Annotation format](#annotation-format)
- [Workflow](#workflow)
- [Neovim plugin](#neovim-plugin)
- [CLI subcommands](#cli-subcommands)
- [Project structure](#project-structure)

---

## Features

- **File picker** — run `gloss` with no arguments to browse `.md` files recursively from the
  current directory, with fuzzy filtering
- **Source view** — raw markdown with syntax highlighting, line numbers, and a cursor
- **Vim-like editing** — `i`, `a`, `o`, `O`, `x`, `dd`, `cc` for inline text editing;
  Enter splits lines; Esc commits
- **Inline annotations** — `ctrl+a` annotates the current line or a visual selection with
  a note stored as an HTML comment
- **Annotation navigation** — `]a` / `[a` jump between annotations; annotated regions are
  highlighted with an amber tint
- **Atomic saves** — `w` writes via a temp file + rename

---

## Installation

### Requirements

- **Go 1.21+** — for building from source

```sh
git clone https://github.com/stefantrost/gloss
cd gloss
make install
```

This installs `gloss` to `~/go/bin/`. Make sure that's in your `PATH`:

```sh
export PATH="$PATH:$HOME/go/bin"
```

| Make target | Effect |
|-------------|--------|
| `make build` | Build `./gloss` locally |
| `make install` | Install to `~/go/bin/gloss` |
| `make test` | Run all tests |
| `make clean` | Remove local binary |

---

## TUI usage

```sh
# Open the file picker in the current directory
gloss

# Open a specific file directly
gloss path/to/plan.md
```

When invoked without arguments, gloss scans the current directory recursively for `.md` files.
Hidden directories are included (useful for `.hermes/plans/`, `.claude/`, etc.); `.git` and
`node_modules` are excluded.

---

## Keybindings

### Normal mode

| Key | Action |
|-----|--------|
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `ctrl+d` | Half page down |
| `ctrl+u` | Half page up |
| `g` | Jump to top |
| `G` | Jump to bottom |
| `v` | Enter visual mode |
| `i` | Enter insert mode at start of line |
| `a` | Enter insert mode at end of line |
| `o` | Open new line below, enter insert mode |
| `O` | Open new line above, enter insert mode |
| `x` | Delete character under cursor |
| `dd` | Delete current line |
| `cc` | Clear current line and enter insert mode |
| `ctrl+a` | Annotate current line |
| `]a` | Jump to next annotation |
| `[a` | Jump to previous annotation |
| `w` | Save file |
| `q` | Quit (warns if unsaved changes) |
| `Q` | Force quit without saving |
| `ZZ` | Save and quit |
| `?` | Toggle help overlay |

### Visual mode

| Key | Action |
|-----|--------|
| `j` / `k` | Extend selection down / up |
| `ctrl+a` | Annotate selection |
| `Esc` | Cancel, back to normal |

### Insert mode

| Key | Action |
|-----|--------|
| type | Edit line |
| `Enter` | Split line at cursor, stay in insert mode |
| `Esc` | Commit edit, return to normal |

### Annotate mode

| Key | Action |
|-----|--------|
| type | Enter annotation text |
| `Enter` | Confirm and insert annotation |
| `Esc` | Cancel |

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
- The annotated region is highlighted in gloss with an amber background tint
- Multiple annotations in the same file are fully supported

### Why this format

When you feed an annotated plan back to an LLM, it reads the bounded region and its note as a
single coherent block. The structure is unambiguous: the model sees the exact lines you're
commenting on, immediately followed by your feedback. No line numbers to drift, no sidecar
files to correlate.

---

## Workflow

1. Ask an LLM to write a plan as a markdown file
2. Open it with `gloss plan.md`
3. Read through; use vim motions to edit text inline, or press `ctrl+a` on any line to annotate
   it, or `v` + `j/k` + `ctrl+a` to annotate a range
4. Save with `w`
5. Feed the annotated file back to the LLM: "here is my plan with feedback inline as HTML
   comments — please revise"
6. Repeat until the plan is solid

---

## Neovim plugin

The Neovim plugin lives at [stefantrost/gloss.nvim](https://github.com/stefantrost/gloss.nvim).

---

## CLI subcommands

The `gloss` binary exposes two subcommands used by the Neovim plugin. Both read from stdin and
write to stdout, so they can be composed with standard Unix tools.

### `gloss parse`

Reads markdown lines from stdin, outputs a JSON array of all annotations.

```sh
cat plan.md | gloss parse
```

```json
[
  {"start": 4, "end": 7, "text": "migrations need a rollback strategy"},
  {"start": 12, "end": 12, "text": "who owns this step?"}
]
```

Line numbers are 0-indexed.

### `gloss annotate`

Reads markdown lines from stdin, inserts annotation markers around the specified line range,
and writes the modified lines to stdout.

```sh
cat plan.md | gloss annotate --start=4 --end=6 --text="needs more detail"
```

| Flag | Description |
|------|-------------|
| `--start=N` | First line of the region to annotate (0-indexed, inclusive) |
| `--end=N` | Last line of the region to annotate (0-indexed, inclusive) |
| `--text=...` | Annotation text |

---

## Project structure

```
gloss/
  cmd/gloss/
    main.go          # entry point: subcommand dispatch, picker/viewer routing
    parse.go         # gloss parse subcommand
    annotate.go      # gloss annotate subcommand
  internal/
    annotation/      # parse, Insert, IsStartMarker, IsEndMarker
    fileio/          # atomic file read/write
    finder/          # recursive .md discovery
    highlight/       # lipgloss line-level syntax highlighting
    picker/          # bubbles/list file picker with fuzzy filter
    ui/              # bubbletea model, keymaps, statusbar
  .goreleaser.yml    # cross-platform release builds
  .github/workflows/
    release.yml      # publishes binaries on git tag push
    ci.yml           # tests on push/PR
```

---

## License

MIT
