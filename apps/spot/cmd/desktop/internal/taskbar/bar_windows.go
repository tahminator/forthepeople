package taskbar

import (
	"fmt"
	"log/slog"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

const (
	addButtonsMethod    = 15
	updateButtonsMethod = 16
	methodCount         = 21

	buttonHasIcon    = 0x2
	buttonHasTooltip = 0x4
	buttonHasFlags   = 0x8
	buttonDisabled   = 0x1
	buttonClicked    = 0x1800

	nonClientAttributes = 1
	hideTitleIcon       = 0x2
	hideTitleMenu       = 0x4
)

var (
	buttonCreatedMessage    = w32.RegisterWindowMessage(w32.MustStringToUTF16Ptr("TaskbarButtonCreated"))
	setWindowThemeAttribute = syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowThemeAttribute")
)

type thumbButton struct {
	mask    uint32
	id      uint32
	bitmap  uint32
	icon    w32.HICON
	tooltip [260]uint16
	flags   uint32
}

type themeOptions struct {
	flags uint32
	mask  uint32
}

type Bar struct {
	press    func(Action)
	playback Playback
	window   w32.HWND
	list     *w32.ITaskbarList3
	icons    map[glyph]w32.HICON
	dark     bool
}

func New(press func(Action)) *Bar {
	return &Bar{press: press}
}

func (b *Bar) Show(playback Playback) {
	b.playback = playback

	if b.window != 0 {
		b.send(updateButtonsMethod)
	}
}

func (b *Bar) HandleMessage(window uintptr, message uint32, wParam, _ uintptr) (uintptr, bool) {
	switch {
	case message == w32.WM_CREATE:
		hideTitleBarIcon(window)
	case message == buttonCreatedMessage && (b.window == 0 || b.window == window):
		b.attach(window)
	case message == w32.WM_SETTINGCHANGE && window == b.window && b.window != 0 && w32.IsSystemCurrentlyDarkMode() != b.dark:
		b.recolor()
	case message == w32.WM_COMMAND && window == b.window && wParam>>16&0xffff == buttonClicked:
		b.click(int(wParam & 0xffff))

		return 0, true
	}

	return 0, false
}

func (b *Bar) attach(window w32.HWND) {
	if b.list == nil {
		list, err := w32.NewTaskbarList3()
		if err != nil {
			slog.Warn("taskbar controls not available", "err", err)

			return
		}

		b.list = list
		b.loadIcons()
	}

	b.window = window
	b.send(addButtonsMethod)
}

func (b *Bar) click(id int) {
	buttons := buttonsFor(b.playback)
	if id < len(buttons) && buttons[id].enabled {
		b.press(buttons[id].action)
	}
}

func (b *Bar) recolor() {
	old := b.icons

	b.loadIcons()
	b.send(updateButtonsMethod)

	for _, icon := range old {
		w32.DestroyIcon(icon)
	}
}

func (b *Bar) loadIcons() {
	b.dark = w32.IsSystemCurrentlyDarkMode()
	b.icons = map[glyph]w32.HICON{}

	for _, g := range []glyph{glyphPrevious, glyphPlay, glyphPause, glyphNext} {
		icon, err := newIcon(g, b.dark)
		if err != nil {
			slog.Warn("taskbar icon not drawn", "err", err)

			continue
		}

		b.icons[g] = icon
	}
}

func (b *Bar) send(method int) {
	buttons := buttonsFor(b.playback)
	native := make([]thumbButton, len(buttons))

	for i, button := range buttons {
		native[i] = thumbButton{
			mask: buttonHasIcon | buttonHasTooltip | buttonHasFlags,
			id:   uint32(i),
			icon: b.icons[button.glyph],
		}
		copy(native[i].tooltip[:], utf16.Encode([]rune(button.tooltip)))

		if !button.enabled {
			native[i].flags = buttonDisabled
		}
	}

	methods := *(**[methodCount]uintptr)(unsafe.Pointer(b.list))

	result, _, _ := syscall.SyscallN(
		methods[method],
		uintptr(unsafe.Pointer(b.list)),
		b.window,
		uintptr(len(native)),
		uintptr(unsafe.Pointer(&native[0])),
	)
	if result != 0 {
		slog.Warn("taskbar controls not shown", "result", fmt.Sprintf("%#x", result))
	}
}

func newIcon(g glyph, white bool) (w32.HICON, error) {
	picture, err := draw(g, w32.GetSystemMetrics(w32.SM_CXSMICON), white)
	if err != nil {
		return 0, err
	}

	return w32.CreateSmallHIconFromImage(picture)
}

func hideTitleBarIcon(window w32.HWND) {
	options := themeOptions{flags: hideTitleIcon | hideTitleMenu, mask: hideTitleIcon | hideTitleMenu}

	result, _, _ := setWindowThemeAttribute.Call(
		window,
		nonClientAttributes,
		uintptr(unsafe.Pointer(&options)),
		unsafe.Sizeof(options),
	)
	if result != 0 {
		slog.Warn("title bar icon not hidden", "result", fmt.Sprintf("%#x", result))
	}
}
