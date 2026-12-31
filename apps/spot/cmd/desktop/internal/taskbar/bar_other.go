//go:build !windows

package taskbar

type Bar struct{}

func New(func(Action)) *Bar {
	return &Bar{}
}

func (*Bar) Show(Playback) {}

func (*Bar) HandleMessage(uintptr, uint32, uintptr, uintptr) (uintptr, bool) {
	return 0, false
}
