package main

/*
#cgo CFLAGS: -x objective-c -Wno-deprecated-declarations
#cgo LDFLAGS: -framework Carbon
#include <Carbon/Carbon.h>

extern void pressed(void);

static OSStatus hotkey(EventHandlerCallRef next, EventRef event, void *data) {
	pressed();
	return noErr;
}

// Carbon still has the only shortcut for all apps that needs no permission.
static void listenForKeys(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		EventTypeSpec press = {kEventClassKeyboard, kEventHotKeyPressed};
		InstallApplicationEventHandler(&hotkey, 1, &press, NULL, NULL);
		EventHotKeyRef key;
		EventHotKeyID id = {'rime', 1};
		RegisterEventHotKey(kVK_ANSI_J, cmdKey | shiftKey, id, GetApplicationEventTarget(), 0, &key);
	});
}
*/
import "C"

var shortcut func()

//export pressed
func pressed() { shortcut() }

// onShortcut calls f for Cmd-Shift-J in any app.
func onShortcut(f func()) {
	shortcut = f
	C.listenForKeys()
}
