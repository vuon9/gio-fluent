# Accessibility

rime draws its controls itself, with Gio, so an app built on it does not get the accessibility of the system's own controls. This page says what works, what does not, and how to report a barrier.

**Screen readers do not work with rime on a desktop.** If people who use your app need one, rime is not ready for it.

## What works

- **The keyboard.** Tab goes from one control to the next, and Enter or Space presses it. Arrow keys go through tabs, menus, lists, tables, trees, calendars and sliders. Esc closes a menu or a dialog, and the keys go back to what had them before. [The keyboard](https://rimeui.dev/docs/window/#keys) says what an app has to add itself.
- **A focus ring.** The control that has the keys shows a ring in the accent color.
- **Contrast.** In the 18 color schemes, in dark and light, the tests check that text has a contrast of at least 4.5 to 1 with what is behind it, which is what WCAG AA asks for small text. They check the 20 code themes too.
- **Scrolling without the glide.** `rime.SetSmoothScroll(false)` turns off smooth scrolling.

## What does not work yet

- **Screen readers.** rime gives controls a name, a kind and a state, and tests them. Gio passes these on to the system on Android only, and rime is not made for Android. VoiceOver, Narrator and Orca get nothing from it. The gallery in the browser is one picture to a screen reader.
- **Less motion.** rime does not read the system's setting for less motion. Menus and dialogs still fade in, and nothing turns off all motion at once.
- **Larger text and more contrast.** rime does not read the system's settings for these either. An app can pick one of three sizes, and its own colors.
- **Some things need a pointer.** These are the values in a chart, the width of a table's columns and of the side column, dragging tabs, and selecting a part of a text that is not in a field. In a code view, Cmd-A or Ctrl-A selects all of it.
- **Contrast that an app changes.** The tests do not cover the look without a color scheme, an app's own colors, or panes that are made more see-through. Text that is disabled is paler on purpose.

## Where it was tried

rime is tested on macOS only. Its gallery also runs in a desktop browser. It has not been tried on Windows or Linux, or with people who use assistive technology.

## Report a barrier

[Open an accessibility issue](https://github.com/vuon9/rime/issues/new?template=accessibility.yml). Say what you wanted to do, what stopped you, and what you use, such as a screen reader or only the keyboard.
