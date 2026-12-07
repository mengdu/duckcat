package frosted

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func sameColorApprox(got color.RGBA, want ui.Color, tol int) bool {
	return absDiffU8(got.R, want.R) <= tol &&
		absDiffU8(got.G, want.G) <= tol &&
		absDiffU8(got.B, want.B) <= tol
}

func TestSurfaceBlursAndRespectsReduceTransparency(t *testing.T) {
	red := ui.RGB(230, 40, 40)
	blue := ui.RGB(40, 80, 230)

	for _, tc := range []struct {
		name string
		dark bool
		base ui.Color
	}{
		{name: "light", dark: false, base: ui.Hex("#ffffff")},
		{name: "dark", dark: true, base: ui.Hex("#202027")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Children(func() {
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Grow(1).FillHeight().Background(red)
						ui.Box(c).Grow(1).FillHeight().Background(blue)
					})
					ui.Box(c).Absolute().Left(50).Top(40).Size(200, 120).
						Radius(10).Material(Surface{Base: tc.base})
				})
			}, 300, 200)
			tt.SetDark(tc.dark)
			tt.Frame()

			img := tt.Image()
			leftInterior := img.RGBAAt(110, 100)
			rightInterior := img.RGBAAt(190, 100)
			nearSplitLeft := img.RGBAAt(148, 100)
			nearSplitRight := img.RGBAAt(152, 100)

			if leftInterior.R <= leftInterior.B {
				t.Fatalf("expected left interior over red to have R > B, got %+v", leftInterior)
			}
			if sameColorApprox(leftInterior, red, 4) || sameColorApprox(leftInterior, tc.base, 4) {
				t.Fatalf("expected frosted tint over red, got %+v", leftInterior)
			}
			if rightInterior.B <= rightInterior.R {
				t.Fatalf("expected right interior over blue to have B > R, got %+v", rightInterior)
			}
			if sameColorApprox(rightInterior, blue, 4) || sameColorApprox(rightInterior, tc.base, 4) {
				t.Fatalf("expected frosted tint over blue, got %+v", rightInterior)
			}
			if nearSplitLeft.B <= leftInterior.B {
				t.Fatalf("expected backdrop blur bleed from blue near split (mid-2 B=%d <= mid-40 B=%d)", nearSplitLeft.B, leftInterior.B)
			}
			if nearSplitRight.R <= rightInterior.R {
				t.Fatalf("expected backdrop blur bleed from red near split (mid+2 R=%d <= mid+40 R=%d)", nearSplitRight.R, rightInterior.R)
			}

			tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
			tt.Frame()
			opaqueImg := tt.Image()
			if got := opaqueImg.RGBAAt(110, 100); !sameColorApprox(got, tc.base, 1) {
				t.Fatalf("ReduceTransparency left pixel = %+v, want %+v", got, tc.base)
			}
			if got := opaqueImg.RGBAAt(190, 100); !sameColorApprox(got, tc.base, 1) {
				t.Fatalf("ReduceTransparency right pixel = %+v, want %+v", got, tc.base)
			}
		})
	}
}

func TestPopoverMenuUsesFrostedBackdrop(t *testing.T) {
	red := ui.RGB(230, 40, 40)
	blue := ui.RGB(40, 80, 230)
	chosen := ""

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			ui.Row(c).Fill().Children(func() {
				ui.Box(c).Grow(1).FillHeight().Background(red)
				ui.Box(c).Grow(1).FillHeight().Background(blue)
			})
			btn := ui.Button(c, "Open").Absolute().Left(120).Top(20).Size(80, 28)
			btn.PopoverMenuButton(func(m *ui.Menu) {
				if m.Item("A").Chosen() {
					chosen = "A"
				}
				if m.Item("B").Chosen() {
					chosen = "B"
				}
			}, MenuButtonOptions(0, 0))
		})
	}, 400, 300)
	tt.SetDark(true)
	tt.Frame()

	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	rowRect, ok := tt.Find("A")
	if !ok {
		t.Fatal("menu item A not found after opening popover menu")
	}
	if rowRect.X >= 185 || rowRect.X+rowRect.W <= 240 {
		t.Fatalf("expected menu row %+v to straddle split at x=200", rowRect)
	}

	y := int(rowRect.Y + rowRect.H/2)
	img := tt.Image()
	leftPx := img.RGBAAt(185, y)
	rightPx := img.RGBAAt(240, y)
	if leftPx.R <= leftPx.B {
		t.Fatalf("expected left menu pixel over red to have R > B, got %+v", leftPx)
	}
	if rightPx.B <= rightPx.R {
		t.Fatalf("expected right menu pixel over blue to have B > R, got %+v", rightPx)
	}

	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	if chosen != "A" {
		t.Fatalf("chosen = %q, want %q", chosen, "A")
	}
}

func TestMenuStyleIsCompact(t *testing.T) {
	openRowRect := func(opts ...ui.PopoverMenuButtonOptions) ui.Rect {
		tt := ui.NewTester(func(c *ui.Context) {
			btn := ui.Button(c, "Open").Absolute().Left(20).Top(20).Size(80, 28)
			btn.PopoverMenuButton(func(m *ui.Menu) {
				m.Item("A").Checked(true)
				m.Item("B")
			}, opts...)
		}, 400, 240)
		tt.Frame()
		if err := tt.Click("Open"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		r, ok := tt.Find("A")
		if !ok {
			t.Fatal("menu item A not found")
		}
		return r
	}

	defaultRect := openRowRect()
	styledRect := openRowRect(MenuButtonOptions(0, 0))
	if styledRect.H >= defaultRect.H {
		t.Fatalf("expected compact menu row height < %.1f, got %.1f", defaultRect.H, styledRect.H)
	}
	if styledRect.W >= defaultRect.W {
		t.Fatalf("expected compact menu row width < %.1f, got %.1f", defaultRect.W, styledRect.W)
	}
}
