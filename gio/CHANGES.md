# Our changes to Gio

This folder is Gio v0.10.3 with the changes below. Each change that Gio takes is one less to carry, so look here when you have time to send one, and before you update Gio.

Last compared with Gio's own code on 28 December 2026, at commit `e415f05`.

## Sent, waiting for an answer

| Change | Where | Pull request |
|---|---|---|
| Variable fonts, such as the Mac's own, show the weight that is asked for | `text/gotext.go` | [gioui/gio#208](https://github.com/gioui/gio/pull/208) |

When it is merged, keep two things that are only ours: text one weight step stronger, and the `opsz` size of 21.

## To send, one at a time

| Change | Where | Before you send it |
|---|---|---|
| `app.FirstClick`: the click that brings a window to the front also presses what is under it (macOS) | `app/os.go`, `app/window.go`, `app/os_macos.go`, `app/os_macos.m` | Ready to split out |
| A window that opens while no display is on, such as with the screen locked, does not crash, and animates once there is one (macOS) | `app/os_darwin.go`, `app/os_macos.go`, `app/os_macos.m`, `app/os_ios.go` | Has a test, `TestDisplayLinkLater` |
| A window whose layer is not opaque mixes with what is behind it as in other Mac apps: the edges of shapes and text, and see-through fills, no longer come out too bright (macOS) | `app/metal_darwin.go`, `glassSource` | Has a test, `TestGlass`, which opens a window: `WINDOW=1 go test -run TestGlass ./app`. Goes with "A window can be see-through" below. Look at iOS too |
| Up to 120 Hz on ProMotion screens | `app/metal_darwin.go`, `app/metal_macos.go`, `app/os_macos.m` | Check a live resize, on a 60 Hz screen too |
| Tabs in a hidden title bar drag without moving the window (`mouseDownCanMoveWindow`) | `app/os_macos.m` | Ready to split out |
| Text typed so soon after Return, an arrow or Cmd-A that no frame came between goes to where that put the caret, not to where it was before (macOS) | `app/os_macos.go` | Has a test, `TestFastKeys`, which opens a window: `WINDOW=1 go test -run TestFastKeys ./app`. Look at the other systems too |
| An app can put the view inside a view of its own: the window still tells of its focus, and closing it does not crash (macOS) | `app/os_macos.m`, `GioWindowDelegate` | Has a test, `TestViewInAnother`, which opens a window: `WINDOW=1 go test -run TestViewInAnother ./app` |
| A tab character is four spaces wide | `widget/text.go` | Has a test, `widget/tab_test.go` |
| Long text lays out faster: only new lines get their place | `text/gotext.go`, `document.append` | Add a benchmark |
| A text in the same font as the one before it does not look for the font again | `text/gotext.go`, `use` | Has a test, `TestSameFont` |
| 3,000 texts stay shaped, not 1,000: a window with more texts than that shaped all of them again in every frame | `text/lru.go`, `maxSize` | Bring numbers: a table of 12 columns on a 4K screen takes 1 ms a frame, not 39 |
| `List.Even`: a far scroll goes there without a layout of every child it passes | `layout/list.go`, `skip` | Has a test, `TestListEven` |
| `Clickable.SkipTab`: Tab goes past one of a group, where the arrow keys go from one to the next | `widget/button.go` | Has a test, `TestClickableSkipTab` |
| `Selectable.SkipTab`: Tab goes past a text that can be selected, which a press still gives the focus | `widget/selectable.go` | Has a test, `TestSelectableSkipTab` |
| `Clickable.History` has presses with Enter and Space too, so that a tooltip goes when its button is pressed | `widget/button.go` | Has a test, `TestClickableHistory` |
| `Source.Focus`: which tag has the keys, to give them back later | `io/input/router.go` | Has a test, `TestSourceFocus` |
| `Source.Bounds`: where the area of any tag is in the window, to put a popup beside a control or scroll to a text that was found | `io/input/router.go` | Has a test, `TestSourceBounds` |
| `Source.FocusBounds`: where that tag is in the window, to put a tooltip beside it | `io/input/router.go` | Has a test, `TestSourceFocusBounds` |
| `Source.StopsIn`: what Tab stops at in an area, and before and after it, for a toolbar that is one stop | `io/input/router.go`, `io/input/key.go` | Has a test, `TestSourceStopsIn` |
| The steps of a mouse wheel glide (macOS), with `pointer.Event.Steps` and `gesture.Glide`, unless `gesture.Smooth` is off. `List.Glide`, `List.Stop`, and `List.Take` scroll a list the same way from outside | `gesture/glide.go`, `gesture/gesture.go`, `layout/list.go`, `io/pointer/pointer.go`, `app/os_macos.go` | Has a test, `TestScrollSteps`. Set `Steps` on the other systems too |
| The same in a browser, which does not say what turned the wheel: `Steps` is a guess from `wheelDeltaX` and `wheelDeltaY` | `app/os_js.go`, `pointerEvent` | Send it with the row above. At a zoom of the page other than 100%, and in Safari and in Firefox on macOS, some steps still jump |
| Emoji show, not empty boxes, when no font of the text has them (macOS). They load with the first one, in one of the font's nine sizes: 20 MB, not 190 | `text/emoji.go`, `text/gotext.go` | Has a test, `TestEmoji`. Look at the other systems too |
| `paint.PushFade`: a layer that gets see-through at its ends, over any background | `op/paint/paint.go`, `internal/ops/ops.go`, `gpu/fade.go`, `gpu/gpu.go` | Has a test, `TestFade` |
| An `Editor` with a `Mask` does not copy or cut what it hides, such as a password | `widget/editor.go`, `command` | Has a test, `TestEditorMaskCopy` |
| `Editor.Spans` and `Selectable.Spans`: parts of a text in colors of their own, such as code | `widget/text.go`, `widget/label.go`, `widget/editor.go`, `widget/selectable.go` | Has a test, `widget/span_test.go` |
| `text.Parameters.Fonts` and `Selectable.Fonts`: parts of a text in fonts and sizes of their own, such as bold words in a sentence | `text/shaper.go`, `text/gotext.go`, `splitByFont`, `text/lru.go`, `widget/text.go`, `widget/selectable.go` | Has a test, `TestFonts`. Ask if they want it in `Label` and `Editor` too |
| Enter in an `Editor` with `SingleLine` adds no space to the text | `widget/editor.go`, `command` | Has a test, `TestEditorEnter` |
| No private AppKit cursors, which the App Store does not allow: a corner's resize cursor is the public one since macOS 15, and `CursorWait` and `CursorProgress` are the arrow | `app/os_macos.m`, `cornerCursor` | Say that it needs the macOS 15 SDK to build |
| A crash shows its own cause, not "unbalanced operation" | `internal/ops/ops.go`, `PopOp` | Ask first: Gio's own tests expect the panic |
| A window that draws takes about 50 MB less memory on a Mac with an Apple chip, until about 2 seconds after its last frame, when macOS takes that memory back anyway: buffers and pictures are written where the GPU reads them, and it does not copy them first. A picture of more than 256 x 256 pixels still needs the GPU, for its smaller versions | `gpu/internal/metal/metal_darwin.go`, `gpu/internal/metal/halve_darwin.go` | Has a test, `TestSmallPicture`. Look at iOS too |
| The fonts, and on macOS the GPU's driver, load beside the rest of the start | `text/shaper.go`, `load`, `app/metal_darwin.go`, `init` | Look at the other systems too |
| A line of new text costs a fraction of what it did: each letter is read from the font once, all lines share it, and its points are only worked out when the GPU draws them for the first time. 3,000 kept lines took 30 MB | `text/glyphs.go`, `op/clip/clip.go`, `OutlineSpec`, `internal/ops/reader.go`, `Outline`, `gpu/gpu.go` | Has tests, `TestLettersOnce` and `TestLinesInOneWindow` |

## To ask about first

| Change | Where | The question |
|---|---|---|
| `paint.InkOp`: dark text and icons on light look as strong as light ones on dark, where blending in linear light made them thinner. Labels and editors of `widget/material` and `Spans` use it | `op/paint/paint.go`, `gpu/gpu.go`, `drawOp`, `internal/ops/ops.go`, `widget/text.go`, `widget/material/label.go`, `widget/material/editor.go` | It makes the dark text of every Gio app stronger. Would Gio take it, or rather correct it in its shaders? Has a test, `TestInk` |
| A window can be see-through | `app/window.go`, `frame` | Ours always clears to transparent. Would Gio take it as an option? |
| Shapes stay drawn from frame to frame | `gpu/covers.go`, `gpu/gpu.go`, `internal/ops/reader.go` | It changes the core of the renderer. Bring numbers |
| The rows of a shape that look the same, as most of a pane, take one row of the atlas, and what is between its sides needs no cover. The atlas was full in one of five frames of a table that scrolls, and every shape was drawn again | `gpu/band.go`, `gpu/gpu.go`, `gpu/covers.go` | Goes with the row above. Has a test, `TestBand` |

## Ours to keep

- **The blur behind glass:** `paint.BackdropOp`, in `gpu/backdrop.go`, `gpu/gpu.go`, and `op/paint/paint.go`.
- **The editor for big files:** `Editor.Unshaped`, `Editor.ClearHistory`, and `Editor.Composition`, in `widget/editor.go` and `widget/text.go`. `Editor.Text` also keeps its string until the text changes.
- **Newer `golang.org/x` libraries**, in `go.mod`, for their security fixes. When you update Gio, keep the higher version of each.

## Drop at the next update

- **Our copy of go-text**, which shapes text for Gio, in `gotext`. It is 13 packages of [v0.3.5](https://github.com/go-text/typesetting/tree/v0.3.5) without their tests, and one change, in `gotext/font/variations.go` and `gotext/font/font.go`: a font with variations, such as the Mac's own, no longer unpacks those of every letter when it loads. Has a test, `gotext/font/gvar_test.go`. It is sent as [go-text/typesetting#343](https://github.com/go-text/typesetting/pull/343). Until then, look for fixes of go-text when you update Gio. Once Gio uses a version with the change, delete `gotext`, and change `gioui.org/gotext` back to `github.com/go-text/typesetting` in the imports.
- **A web page crashed with many controls in a frame**, such as a list scrolled fast: Go 1.26 and 1.27 crash there when they look for `nil` in a large map ([go.dev/issue/83042](https://go.dev/issue/83042)). `handlerFor` in `io/input/router.go` avoids it. Drop it when rime needs Go 1.28.
- **The back and forward mouse buttons** on macOS and X11. Gio has them since 22 October 2026.

## Send a change

1. Clone [gioui/gio](https://github.com/gioui/gio) and make a branch from its `main`.
2. Write the smallest version of the change, with a test that fails without it. Leave out what is only our taste.
3. Commit with `git commit -s`. Gio needs the `Signed-off-by` line, and asks that commit messages do not mention automated tools.
4. Start the message with the package, as in `text: apply the requested weight to variable fonts`.
5. Open a pull request, and move the change to "Sent" here.

## Update Gio

1. Save our changes as a patch, from the root of rime. The first command prints the folder of Gio v0.10.3:

   ```bash
   go mod download -json gioui.org@v0.10.3
   diff -ruN <that folder> gio > gio.patch
   ```

2. Put the new version of Gio in this folder, and apply the patch. On 28 December 2026 it clashed in five places: two in `app/os_macos.go`, and one each in `app/os_macos.m`, `app/os_x11.go`, and `text/gotext.go`.
3. Leave out what Gio has by then.
4. Run the tests in this folder and in rime, and open the gallery.
5. Change the version and the date at the top of this page, and the version in the README.
