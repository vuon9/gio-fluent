---
name: rime-ui
description: Add rime, UI components on frosted glass for desktop apps written in Go with Gio, to an app, or build a window with it. Use when a Go desktop app needs buttons, forms, tables, menus, dialogs, a chat, a code view or settings, or when its code imports github.com/vuon9/rime.
---

# rime

## Read first

- How to add it, a first window, and how a frame works: https://rimeui.dev/docs/index.md
- A whole window to start from, and the order its parts are laid out in: https://rimeui.dev/docs/window/index.md
- The list of all components, each with a link to its own page: https://rimeui.dev/docs/components/index.md. Read the list, then only the pages you need.
- Colors, corners, sizes, motion and the names of all icons: https://rimeui.dev/docs/look/index.md
- Whole pages, with links to their code: https://rimeui.dev/docs/examples/index.md

## Steps

1. If `go.mod` does not have rime yet, follow "Add it to an app" in the first link.
2. Find the component that fits in the list, open its page, and start from its code. The list also has the names other sets use, such as select, modal or sidebar, and what each is here.
3. Look names up with `go doc github.com/vuon9/rime`, such as `go doc github.com/vuon9/rime Theme.Button`. Do not guess them.
4. Draw the window to a picture in dark and in light with a test, and look at both: "See your own window" in https://rimeui.dev/docs/window/index.md. It needs no permission for the screen. Then do "A last check" there, also with a dialog, a notification and the smallest window: nothing is covered or cut off, it lines up, one thing stands out, and every text is true. Fix what you see, and draw it again.
5. Build the app and run it. For a Mac app that opens with a double click, see "An app that opens with a double click" in the first link.

## Rules

- Keep the `replace` line for `gioui.org` in `go.mod`. rime does not build without it.
- Do not guess the width of a column. Give it `Fit`, for dates, sums and states, and let the main one take the rest.
- Give things of one kind, such as categories, a color with `th.Hue`: the same number for the same kind, in a `Badge` and in a `MeterIn`.
- Use rime's parts as they are. If one is missing, tell the user instead of making a copy.
- rime is new. Names still change, and it is tested on macOS only. Tell the user when the app is for Windows or Linux.
