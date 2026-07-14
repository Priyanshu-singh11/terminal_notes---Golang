<div align="center">

# ✦ Terminal Notes

**A fast, keyboard-driven note-taking TUI for your terminal — built with Bubble Tea.**

Create, browse, edit, and delete Markdown notes without ever leaving your shell.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)
![Bubble Tea](https://img.shields.io/badge/Bubble_Tea-TUI_Framework-FF75B7?style=flat-square&logo=terminal&logoColor=white)
![Lip Gloss](https://img.shields.io/badge/Lip_Gloss-Styling-874BFD?style=flat-square&logo=stylelint&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-macOS_|_Linux_|_Windows-2E3440?style=flat-square&logo=gnu-bash&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)

</div>

<br/>

## Table of Contents

![section-overview](https://img.shields.io/badge/-Overview-2E3440?style=flat-square&logo=readthedocs&logoColor=white) &nbsp;
![section-features](https://img.shields.io/badge/-Features-2E3440?style=flat-square&logo=star&logoColor=white) &nbsp;
![section-stack](https://img.shields.io/badge/-Tech_Stack-2E3440?style=flat-square&logo=go&logoColor=white) &nbsp;
![section-keys](https://img.shields.io/badge/-Keybindings-2E3440?style=flat-square&logo=keyboard&logoColor=white) &nbsp;
![section-install](https://img.shields.io/badge/-Install-2E3440?style=flat-square&logo=download&logoColor=white) &nbsp;
![section-structure](https://img.shields.io/badge/-Structure-2E3440?style=flat-square&logo=files&logoColor=white)

---

## ![i](https://img.shields.io/badge/-Overview-FF385C?style=flat-square&logo=readthedocs&logoColor=white)

Terminal Notes is a minimal, self-contained note vault that lives entirely in your terminal. Notes are saved as plain `.md` files under `~/.terminal-notes`, so there's no database, no server, and no lock-in — just files you already own, wrapped in a clean interactive UI powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea).

```
 ┌──────────────────────────────────────────┐
 │           WELCOME TO TODO APP             │
 └──────────────────────────────────────────┘

  Your all notes
  ─────────────────
  > groceries.md          Modified 14-07-2026 09:12
    project-ideas.md      Modified 12-07-2026 21:40
    meeting-notes.md      Modified 10-07-2026 08:03

  ┌ Note deleted ────────────┐
  └───────────────────────────┘

  ctrl+N: New file  ctrl+L: List  Esc: back  ctrl+Q: quit
```

---

## ![f](https://img.shields.io/badge/-Features-FF385C?style=flat-square&logo=star&logoColor=white)

<table>
<tr>
<th align="left" width="220">Capability</th>
<th align="left">Details</th>
</tr>
<tr>
<td>![new](https://img.shields.io/badge/-New_Note-6DA55F?style=flat-square&logo=markdown&logoColor=white)</td>
<td>Create a new <code>.md</code> file in the vault directly from the input prompt (<code>ctrl+N</code>)</td>
</tr>
<tr>
<td>![list](https://img.shields.io/badge/-Browse-4F46E5?style=flat-square&logo=list&logoColor=white)</td>
<td>Scrollable, filterable list of every note in your vault (<code>ctrl+L</code>), with last-modified timestamps</td>
</tr>
<tr>
<td>![edit](https://img.shields.io/badge/-Edit-8B5CF6?style=flat-square&logo=vim&logoColor=white)</td>
<td>Open any note into a full-screen textarea editor and write freely</td>
</tr>
<tr>
<td>![save](https://img.shields.io/badge/-Save-2E7D32?style=flat-square&logo=icloud&logoColor=white)</td>
<td>Write changes back to disk in place with <code>ctrl+S</code> — truncates and rewrites the file safely</td>
</tr>
<tr>
<td>![delete](https://img.shields.io/badge/-Delete-D32F2F?style=flat-square&logo=trash&logoColor=white)</td>
<td>Remove a note from the list view with <code>ctrl+D</code>, instantly refreshing the vault</td>
</tr>
<tr>
<td>![toast](https://img.shields.io/badge/-Toast_Popup-FF9800?style=flat-square&logo=googlemessages&logoColor=white)</td>
<td>A self-dismissing confirmation popup ("Note deleted") appears after deletion and auto-hides after 2 seconds via <code>tea.Tick</code></td>
</tr>
<tr>
<td>![nav](https://img.shields.io/badge/-Keyboard_First-455A64?style=flat-square&logo=keyboardio&logoColor=white)</td>
<td>Every action is a single keybinding — no mouse required</td>
</tr>
<tr>
<td>![alt](https://img.shields.io/badge/-Alt_Screen-263238?style=flat-square&logo=windowsterminal&logoColor=white)</td>
<td>Runs in the terminal's alternate screen buffer, so your shell history stays clean on exit</td>
</tr>
</table>

---

## ![t](https://img.shields.io/badge/-Tech_Stack-FF385C?style=flat-square&logo=go&logoColor=white)

| Layer | Library |
|---|---|
| Language | ![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white) |
| TUI Framework | ![Bubbletea](https://img.shields.io/badge/bubbletea-FF75B7?style=flat-square&logo=charmbracelet&logoColor=white) `github.com/charmbracelet/bubbletea` |
| Components | ![Bubbles](https://img.shields.io/badge/bubbles-874BFD?style=flat-square&logo=charmbracelet&logoColor=white) `github.com/charmbracelet/bubbles` (`list`, `textinput`, `textarea`) |
| Styling | ![Lipgloss](https://img.shields.io/badge/lipgloss-FF6AC1?style=flat-square&logo=charmbracelet&logoColor=white) `github.com/charmbracelet/lipgloss` |
| Storage | Plain Markdown files in `~/.terminal-notes` |

---

## ![k](https://img.shields.io/badge/-Keybindings-FF385C?style=flat-square&logo=keyboard&logoColor=white)

| Key | Action |
|---|---|
| `ctrl+n` | Open the new-note input prompt |
| `ctrl+l` | Show the list of all saved notes |
| `enter` | Confirm filename / open selected note |
| `ctrl+s` | Save and close the current note |
| `ctrl+d` | Delete the selected note (while list is open) |
| `esc` | Back out of input, editor, or list view |
| `ctrl+c` / `q` | Quit the app |

---

## ![in](https://img.shields.io/badge/-Installation-FF385C?style=flat-square&logo=download&logoColor=white)

### Prerequisites

![req-go](https://img.shields.io/badge/-Go_1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)

### Steps

```bash
# Clone the repository
git clone https://github.com/<your-username>/terminal-notes.git
cd terminal-notes

# Install dependencies
go mod tidy

# Run it
go run .
```

Notes are stored at:

```bash
~/.terminal-notes/
```

### Build a binary

```bash
go build -o terminal-notes .
./terminal-notes
```

---

## ![s](https://img.shields.io/badge/-Project_Structure-FF385C?style=flat-square&logo=files&logoColor=white)

```
terminal-notes/
├── main.go        # Model, Update, View — core Bubble Tea program loop
├── styles.go       # Lipgloss style definitions (header, input, textarea, popup, list)
└── go.mod
```

---

## ![r](https://img.shields.io/badge/-Roadmap-FF385C?style=flat-square&logo=trello&logoColor=white)

- [ ] Rename existing notes
- [ ] Search / fuzzy-filter across note contents, not just filenames
- [ ] Confirm-before-delete prompt (currently deletes immediately on `ctrl+d`)
- [ ] Config file for vault path and theme colors
- [ ] Tagging / categorization support

---

## ![c](https://img.shields.io/badge/-Contributing-FF385C?style=flat-square&logo=git&logoColor=white)

1. Fork the repo
2. Create a branch: `git checkout -b feature/my-feature`
3. Commit: `git commit -m "Add my feature"`
4. Push: `git push origin feature/my-feature`
5. Open a Pull Request

---

## ![l](https://img.shields.io/badge/-License-FF385C?style=flat-square&logo=opensourceinitiative&logoColor=white)

Distributed under the **MIT License**. See [`LICENSE`](LICENSE) for details.

<div align="center">
<br/>

![Made with Go](https://img.shields.io/badge/Made_with-Go-00ADD8?style=flat-square&logo=go&logoColor=white)

</div>
