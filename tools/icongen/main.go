package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo/ui"
)

func CurrentDir() string {
	_, filename, _, _ := runtime.Caller(1)
	return path.Dir(filename)
}

// frame is the width of the art's own pixel tile border (a dark outline
// and a light bevel), in pixels of the 1254 px art.
const frame = 52

func main() {
	f, err := os.Open(filepath.Join(CurrentDir(), "icon.png"))
	if err != nil {
		log.Fatal(err)
	}
	art, err := png.Decode(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}

	isDev := len(os.Args) > 1 && os.Args[1] == "dev"

	// macOS 26 shrinks an icon that does not fit its rounded tile onto a
	// gray frame, and the art's tile has square, stepped corners. So the
	// border is cropped off and the inside clipped to the tile instead.
	// b := art.Bounds()
	// inside := art.(interface {
	// 	SubImage(image.Rectangle) image.Image
	// }).SubImage(b.Inset(frame))
	bitmap := ui.NewBitmap(art)
	view := func(c *ui.Context) {
		c.Root().Background(ui.Transparent)
		ui.Column(c).Fill().Center().Children(func() {
			linear := ui.LinearGradient{
				From:  ui.Hex("#A5B8FF"),
				To:    ui.Hex("#8B72D8"),
				Angle: 135,
			}
			if isDev {
				linear = ui.LinearGradient{
					From:  ui.Hex("#ffdea5"),
					To:    ui.Hex("#d8ae72"),
					Angle: 135,
				}
			}
			// The macOS icon grid: an 824 DIP squircle on a 1024 canvas.
			ui.Column(c).Size(824, 824).Radius(185).Padding(42).Clip().
				// Background(ui.Hex("#fff")).
				LinearGradient(linear).
				// Shadow(0, 18, 40, 0, ui.RGBA(0, 0, 0, 0.35)).
				Children(func() {
					ui.Image(c, bitmap).Fit(ui.Contain)
				})
		})
	}
	img := ui.Render(view, 1024, 1024, 1)
	iconName := "icon.png"
	if isDev {
		iconName = "icon-dev.png"
	}

	out, err := os.Create(filepath.Join(CurrentDir(), fmt.Sprintf("../../resources/%s", iconName)))
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	// An *image.RGBA encodes as an 8-bit PNG; macOS 26 frames an icns of
	// 16-bit ones as a legacy icon.
	if err := png.Encode(out, img); err != nil {
		log.Fatal(err)
	}
}
