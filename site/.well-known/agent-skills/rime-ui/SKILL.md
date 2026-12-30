---
name: rime-ui
description: Add rime, UI components on frosted glass for desktop apps written in Go with Gio, to an app, or build a window with it. Use when a Go desktop app needs buttons, forms, tables, menus, dialogs, a chat, a code view or settings, or when its code imports github.com/vuon9/rime.
---

# rime

## Read first

- How to add it, a first window, and how a frame works: https://rimeui.dev/docs/index.md
- A whole window to start from, and the order its parts are laid out in: https://rimeui.dev/docs/window/index.md
- Every component, with its code and all its options: https://rimeui.dev/docs/components/index.md
- Colors, corners, sizes and motion: https://rimeui.dev/docs/look/index.md
- Whole pages, with links to their code: https://rimeui.dev/docs/examples/index.md

## Steps

1. If `go.mod` does not have rime yet, follow "Add it to an app" in the first link.
2. Find the component that fits, and start from its code. The components page lists the names other sets use, such as select, modal or sidebar, and what each is here.
3. Look names up with `go doc github.com/vuon9/rime`, such as `go doc github.com/vuon9/rime Theme.Button`. Do not guess them.
4. Build the app, run it, and look at the window in dark and in light.

## Rules

- Keep the `replace` line for `gioui.org` in `go.mod`. rime does not build without it.
- Use rime's parts as they are. If one is missing, tell the user instead of making a copy.
- rime is new. Names still change, and it is tested on macOS only. Tell the user when the app is for Windows or Linux.
