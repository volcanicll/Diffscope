# Diffscope

A native, minimal, local diff viewer for reviewing Git changes and committing
them, in Go with [MyGo](https://mygo.egoist.dev/)'s native UI. No webview, no
JavaScript: the window is drawn by MyGo on the GPU, with the system's fonts,
accent color, dark mode, menus and vibrancy.

[Website](https://volcanicll.github.io/Diffscope/) ·
[Download](https://github.com/volcanicll/Diffscope/releases)

<img src="site/screenshot.png" width="1280" alt="Diffscope reviewing a repository's changes: the mode rail, the navigator's file tree, and one continuous split diff with syntax highlighting" />

## Features

- **One continuous diff**: all, staged or unstaged changes against `HEAD`,
  chosen from the title bar's All / Staged / Unstaged control, in a single
  scrolling document. Each file is a sticky bar over its lines, the
  line-number gutter keeps one width for the whole document, and unchanged
  gaps expand 100 lines at a time or all at once.
- **Split and unified diffs** (View → Diff) with syntax highlighting
  (the Licht and Dunkel palettes) and word-level change highlighting. New
  and deleted files show in one column.
- **A stable frame**: the mode rail keeps Changes, History, Pull requests
  (only when the repository has a GitHub remote) and Repository in place,
  and the navigator beside it lists the files, commits, pull requests or
  work-tree files of the mode. The title bar holds the repository, branch
  and scope — or the commit, branch or pull request being reviewed — so
  hiding the navigator loses no context.
- **Viewed files**: marking a file viewed collapses it, and it opens again
  once it changes. Generated files (lockfiles, `*.min.js`, protobufs,
  snapshots, …) and dependency folders (`node_modules`, `vendor`, `dist`,
  …) start collapsed.
- **Review comments**: click a line to select it, then <kbd>Enter</kbd> or
  the `+` that appears on hover to comment on it — or press
  <kbd>J</kbd>/<kbd>K</kbd> and <kbd>Enter</kbd> to comment on a hunk. The
  annotation gutter at the right of the code marks every line with a
  discussion, without moving the code. Copy every comment as Markdown,
  with the diff around it, for an agent or a colleague (<kbd>⌘⇧M</kbd>).
- **Commit dock**: the files you choose, a subject and a description, at
  the bottom of the navigator. The diff never leaves the screen as it
  opens, and committing refreshes it. Other staged work stays staged.
- **History**: browse commits, review any of them against its first parent,
  or compare the work tree with where it branched off a branch — and switch
  the checked-out branch from the title bar's branch chip.
- **Repository browser** (<kbd>⌘4</kbd>): the files of the work tree. A
  file opens in place over the diff, with an in-file find bar and picture
  previews (images and SVG); closing it returns to the same scroll.
- **Terminal** (<kbd>⌃`</kbd>): a real shell in a pty, under the review or
  beside it (View → Terminal Position), with a tab per session
  (<kbd>⌃⇧`</kbd> opens another). Dragging the divider resizes the panel,
  and its content re-wraps as it moves, the shell's prompt with it; closing
  the last tab hides the panel. The panel's tab strip has a context menu for
  all of this too.
- **Pull requests**: list the open pull requests of the repository's GitHub remote
  (<kbd>⌘3</kbd>) and review any of them, open or not. Diffscope fetches its
  commits into your clone, so it reads as local changes do: highlighted,
  expandable, with pictures. The pull request's state, number, title,
  author, branches and stats stay in a strip above the diff, its
  description one click away. Its files group by kind (code, tests, docs,
  config, dependencies, generated), each group with how much of it you
  viewed; review threads show under their lines, to reply to and resolve;
  comments go out alone or into your review, which you submit as a comment,
  an approval or a request for changes. A quiet banner says when new
  commits are pushed.
- **Find in diffs** (<kbd>⌘F</kbd>), a **file filter** (<kbd>⌘P</kbd>) and a
  **command bar** (<kbd>⌘K</kbd> or <kbd>⌘⇧P</kbd>).
- Image previews of changed pictures; a file tree with change counts and
  status letters; a banner when the work tree changes; a welcome screen
  with the recent repositories when what opens is not a repository.
- Navigator rows select files, directories, commits and pull requests on
  pointer press, showing the new selection as the navigator takes focus.
  Directory disclosure and button actions activate on release.
- **Transitions** as the views switch: the navigator slides open and
  closed, the terminal panel slides in under or beside the review, and a
  mode's list fades as it changes. macOS's Reduce Motion is respected.
- **A file's right-click menu**, in the file tree, the Repository view and
  on a file's bar: copy its relative or absolute path, or rename and
  delete it in the work tree, the delete asking first.
- **File icons** of each kind of file, in its color, drawn as the file tree
  of [@pierre/trees](https://www.npmjs.com/package/@pierre/trees) does.

## Usage

```sh
go run . [<commit> | <branch> | <pull request>] [<path>]
```

- `diffscope` reviews the uncommitted changes of the repository you are in.
- `diffscope HEAD~1` reviews a commit, against its first parent.
- `diffscope main` compares the work tree, committed or not, with where it
  branched off `main`.
- `diffscope --pr 123`, `diffscope owner/repo#123` or `diffscope
  https://github.com/owner/repo/pull/123` reviews a pull request of the
  repository's GitHub remote (`upstream`, else `origin`).
- `diffscope ../other-repo` opens another repository.

Every repository opens in a window of its own, except **File → Open
Folder…** (<kbd>⌘O</kbd>) from a review window, which asks whether the
folder opens there or in a new window; a folder dropped on a window opens
there. **Diffscope → Install Command Line Tool…** installs a `diffscope`
command that opens the app on the repository it runs in. Started from Finder
or the Dock, the app reopens the repository opened last, and **File → Open
Recent** lists the ten opened lately. **File → Open Commit…**
(<kbd>⌘⇧C</kbd>) reviews any commit by its hash.

### Keyboard

| Keys | |
|---|---|
| <kbd>⌘K</kbd> / <kbd>⌘⇧P</kbd> | Command bar |
| <kbd>⌘P</kbd> | Filter files |
| <kbd>⌘F</kbd> | Find in diffs |
| <kbd>⌘1</kbd> / <kbd>⌘2</kbd> / <kbd>⌘3</kbd> / <kbd>⌘4</kbd> | Changes / History / Pull requests / Repository |
| <kbd>⌃1</kbd> / <kbd>⌃2</kbd> / <kbd>⌃3</kbd> | All / Staged / Unstaged changes |
| <kbd>J</kbd> / <kbd>K</kbd>, <kbd>^↓</kbd> / <kbd>^↑</kbd> | Next / previous hunk |
| <kbd>⇧⌘]</kbd> / <kbd>⇧⌘[</kbd> | Next / previous file |
| <kbd>V</kbd> | Mark the current file viewed |
| <kbd>Enter</kbd> | Comment on the selected line or hunk |
| <kbd>Esc</kbd> | Close the commit dock, a sheet, the preview or the find; clear the selection |
| <kbd>⌘↩</kbd> | Commit from the dock; add the comment, in its field |
| <kbd>⌘⇧M</kbd> | Copy review comments as Markdown |
| <kbd>⌘⇧B</kbd> | Toggle the navigator |
| <kbd>⌃`</kbd> / <kbd>⌃⇧`</kbd> | Toggle the terminal / open a terminal tab |
| <kbd>⌘⇧V</kbd> | View options |
| <kbd>⌘O</kbd> | Open folder |
| <kbd>⌘⇧C</kbd> | Open commit… |
| <kbd>⌘⇧O</kbd> | Open the file in your editor |
| <kbd>⌥Z</kbd> | Toggle word wrap |
| <kbd>⌘R</kbd> | Refresh the changes |
| <kbd>⌘,</kbd> | Open the config file |
| <kbd>⌘+</kbd> / <kbd>⌘−</kbd> / <kbd>⌘0</kbd> | Code font size |
| <kbd>⇧?</kbd> | All the shortcuts |

## Configuration

Settings live in `~/.diffscope/diffscope.jsonc`
(**Diffscope → Open Config File…**, <kbd>⌘,</kbd>), and apply to open
windows as the file changes:

```jsonc
{
  "settings": {
    "codeFontFamily": "",          // e.g. "JetBrains Mono"; empty is SF Mono
    "codeFontSize": 13,
    "copyCommentsOnClose": false,  // copy the comments when a window closes
    "diffStyle": "split",          // or "unified"
    "editorCommand": "",           // e.g. "zed {file}:{line}"
    "githubToken": "",             // empty uses the GitHub CLI's (gh auth login)
    "aiAgent": "",                 // claude, codex, opencode or pi
    "aiModel": "",                 // the model of that agent, empty is its own
    "reviewCommentsPrefix": "# Address these Review Comments",
    "terminalPosition": "bottom",  // or "right"
    "showWhitespace": false,
    "theme": "system",             // or "light", "dark"
    "wordWrap": false
  }
}
```

The navigator always sits beside the mode rail, on the left; an older
`sidebarPosition` value is accepted and ignored.

Files open in `$DIFFSCOPE_EDITOR` or `editorCommand` (`{file}`, `{line}` and
`{repo}` are replaced), else VS Code, else the app the system opens them
with.

Pull requests need no token to be read when they are public; to comment and
review, or to read private ones, sign in with the GitHub CLI (`gh auth
login`), or set `githubToken`, `$DIFFSCOPE_GITHUB_TOKEN`, `$GH_TOKEN` or
`$GITHUB_TOKEN`.

What the window remembers is a file of its own, in the platform's user-data
directory — `~/Library/Application Support/Diffscope/state.json` on macOS,
`~/.config/Diffscope/state.json` on Linux, `%AppData%\Diffscope\state.json`
on Windows. It holds the navigator's width and whether it showed, the
terminal's size and whether it showed, the ten repositories opened lately,
and, per repository, which files were marked viewed, the mode and scope,
and the commit message left unfinished.

## Development

```sh
go tool mygo dev          # the app, rebuilt as you edit
go test ./...             # including the views, run without a window
go tool mygo build        # Diffscope.app and a disk image in build/
go run ./tools/genicon    # render resources/icon.svg to the app icon
go run ./tools/genfileicons <@pierre/trees package>  # update the file icons
```

To release, push a tag: `git tag v0.1.0 && git push origin v0.1.0`. The
Release workflow tests, builds the universal app and its disk image, and
publishes them to a GitHub release, with the version of the tag.

`DIFFSCOPE_SNAPSHOTS=<dir> go test ./internal/app` saves PNGs of the views
the tests drive, and `DIFFSCOPE_CAPTURE=<file.png>` makes the app save a
picture of its window once loaded, then quit. `DIFFSCOPE_DEBUG=1` logs every
git command with its duration, the frames that take more than 4 ms to build,
and whenever the main thread keeps work waiting over 30 ms.
`DIFFSCOPE_NAME=<name>` runs a build apart from the installed app, which
would otherwise take its windows. `DIFFSCOPE_CPUPROFILE=<file>` and
`DIFFSCOPE_STARTUP_PROFILE=<file>` write CPU profiles.

The landing page is `site/index.html`: one self-contained file, with no
build step. Open it in a browser, or serve `site/` to preview it at a
local address. Pushes that change `site/` deploy it to GitHub Pages
(https://volcanicll.github.io/Diffscope/) through
`.github/workflows/pages.yml`.

The code is in three layers:

- `main.go`: the entry point, and nothing else.
- `internal/app`: the window and its views — the frame (`view.go`,
  `rail.go`, `sidebar.go`), the document (`diffview.go`, `rows.go`,
  `spans.go`), the navigator's modes (`browse.go`, `pull.go`,
  `pullview.go`), the commit dock (`commit.go`), the terminal
  (`terminal.go`), the command bar and the sheets (`palette.go`), the
  comments and the annotation index (`comments.go`, `annotations.go`),
  the file kinds (`groups.go`), the load (`load.go`), the settings and the
  state (`config.go`), and the menus (`menu.go`).
- `internal/*`: the libraries the window needs — `git` (the repository
  through the `git` command), `diff` (patches and word-level differences),
  `highlight` (syntax highlighting with Chroma), `github` (pull requests,
  through `gh` or a token), `agent` (the coding agents' review, kept behind
  a disabled flag), `fileicon` (the file tree's icons), `vt` (the terminal
  emulator, adapted from `charmbracelet/x/vt`), `shellenv` (the shell's
  login environment) and `proc` (the commands the app runs).

See [ARCHITECTURE.md](ARCHITECTURE.md) for how a review travels from a `git`
command to the screen.

## Not (yet) implemented

AI review (the code is kept behind a disabled flag, so this build shows no
entry to it), LLM walkthroughs, GitHub and GitLab pull request review
beyond GitHub, Markdown previews, editing files in place, definition
lookup, `a..b` ranges, and separate cards for the staged and unstaged parts
of a file (Diffscope shows a file's changes against `HEAD` as one; the
title bar's All / Staged / Unstaged control switches between them).

## License

MIT. See [LICENSE](LICENSE).
