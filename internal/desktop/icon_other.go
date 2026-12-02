//go:build !windows

package desktop

import (
	"github.com/diiyw/quiz/assets"
	"github.com/onix-engine/onix/window"
	windowpng "github.com/onix-engine/onix/window/codec/png"
)

func setWindowIcon(ctx *window.Context) error {
	ctx.SetIconDecoder(windowpng.Decoder{})
	return ctx.SetIcon(assets.IconPNG)
}
