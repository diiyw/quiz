package desktop

import (
	"github.com/diiyw/quiz/assets"
	"github.com/onix-engine/onix/window"
	windowpng "github.com/onix-engine/onix/window/codec/png"
	"golang.org/x/sys/windows"
)

func setWindowIcon(ctx *window.Context) error {
	const (
		quizIcon  = 1 // Resource ID emitted by scripts/native_packages.py.
		wmSetIcon = 0x0080
		iconSmall = 0
		iconBig   = 1
	)
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	user32 := windows.NewLazySystemDLL("user32.dll")
	module, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	icon, _, _ := user32.NewProc("LoadIconW").Call(module, quizIcon)
	if icon == 0 {
		// Builds without the Windows resource still carry the PNG.
		ctx.SetIconDecoder(windowpng.Decoder{})
		return ctx.SetIcon(assets.IconPNG)
	}
	// LoadIconW returns a shared handle owned by the system.
	sendMessage := user32.NewProc("SendMessageW")
	sendMessage.Call(ctx.NativeHandle(), wmSetIcon, iconBig, icon)
	sendMessage.Call(ctx.NativeHandle(), wmSetIcon, iconSmall, icon)
	return nil
}
