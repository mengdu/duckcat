package host

import (
	"duckcat/internal/config"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBorderWidthForScale(t *testing.T) {
	for _, tc := range []struct {
		name       string
		configBW   float32
		hasConfig  bool
		scale      float32
		wantBorder float32
	}{
		{name: "nil config unknown scale", scale: 0, wantBorder: 1},
		{name: "nil config 1x", scale: 1, wantBorder: 1},
		{name: "nil config 1.25x", scale: 1.25, wantBorder: 1},
		{name: "nil config 1.5x", scale: 1.5, wantBorder: 1},
		{name: "nil config 1.75x", scale: 1.75, wantBorder: 1},
		{name: "nil config 2x", scale: 2, wantBorder: 0.5},
		{name: "nil config 3x", scale: 3, wantBorder: 0.5},
		{name: "zero config 1x", hasConfig: true, configBW: 0, scale: 1, wantBorder: 1},
		{name: "zero config 2x", hasConfig: true, configBW: 0, scale: 2, wantBorder: 0.5},
		{name: "explicit 0.5 clamped at 1x", hasConfig: true, configBW: 0.5, scale: 1, wantBorder: 1},
		{name: "explicit 0.5 clamped at 1.5x", hasConfig: true, configBW: 0.5, scale: 1.5, wantBorder: 1},
		{name: "explicit 0.5 preserved at 2x", hasConfig: true, configBW: 0.5, scale: 2, wantBorder: 0.5},
		{name: "explicit 1.5 preserved at 1x", hasConfig: true, configBW: 1.5, scale: 1, wantBorder: 1.5},
		{name: "explicit 1.5 preserved at 2x", hasConfig: true, configBW: 1.5, scale: 2, wantBorder: 1.5},
		{name: "explicit 2 preserved at 1x", hasConfig: true, configBW: 2, scale: 1, wantBorder: 2},
		{name: "explicit 2 preserved at 2x", hasConfig: true, configBW: 2, scale: 2, wantBorder: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &Host{}
			if tc.hasConfig {
				h.Config = &config.Config{
					Appearance: config.Appearance{BorderWidth: tc.configBW},
				}
			}
			if got := h.BorderWidthForScale(tc.scale); got != tc.wantBorder {
				t.Fatalf("BorderWidthForScale(%v) = %v, want %v", tc.scale, got, tc.wantBorder)
			}
		})
	}
}

func TestHostBorderWidthUsesDisplayScale(t *testing.T) {
	h := &Host{}
	for _, tc := range []struct {
		scale float32
		want  float32
	}{
		{0, 1},
		{1, 1},
		{2, 0.5},
	} {
		h.DisplayScale = tc.scale
		if got := h.BorderWidth(); got != tc.want {
			t.Fatalf("DisplayScale=%v: BorderWidth() = %v, want %v", tc.scale, got, tc.want)
		}
	}
}

func TestWindowDisplayScaleNilWindow(t *testing.T) {
	if got := WindowDisplayScale(nil); got != 1 {
		t.Fatalf("WindowDisplayScale(nil) = %v, want 1", got)
	}
}

func TestZoomStepsAndApply(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  *config.Config
		want float32
	}{
		{name: "nil config", cfg: nil, want: 1},
		{name: "zero", cfg: &config.Config{}, want: 1},
		{name: "negative", cfg: &config.Config{Appearance: config.Appearance{Zoom: -1}}, want: 1},
		{name: "nan", cfg: &config.Config{Appearance: config.Appearance{Zoom: float32(math.NaN())}}, want: 1},
		{name: "inf", cfg: &config.Config{Appearance: config.Appearance{Zoom: float32(math.Inf(1))}}, want: 1},
		{name: "below min", cfg: &config.Config{Appearance: config.Appearance{Zoom: 0.1}}, want: minZoom},
		{name: "above max", cfg: &config.Config{Appearance: config.Appearance{Zoom: 9}}, want: maxZoom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &Host{Config: tc.cfg}
			if got := h.CurrentZoom(); got != tc.want {
				t.Fatalf("CurrentZoom() = %v, want %v", got, tc.want)
			}
		})
	}

	h := &Host{}
	wantIn := []float32{1.1, 1.25, 1.5, 1.75, 2, 2.5, 3, 3}
	for _, want := range wantIn {
		h.ZoomIn()
		if got := h.CurrentZoom(); got != want {
			t.Fatalf("ZoomIn() -> %v, want %v", got, want)
		}
	}

	h.ResetZoom()
	if got := h.CurrentZoom(); got != 1 {
		t.Fatalf("ResetZoom() -> %v, want 1", got)
	}
	if h.Config.Appearance.Zoom != 0 {
		t.Fatalf("ResetZoom stored Zoom = %v, want 0", h.Config.Appearance.Zoom)
	}

	wantOut := []float32{0.9, 0.8, 0.75, 0.67, 0.5, 0.5}
	for _, want := range wantOut {
		h.ZoomOut()
		if got := h.CurrentZoom(); got != want {
			t.Fatalf("ZoomOut() -> %v, want %v", got, want)
		}
	}

	h.SetZoom(1.25)
	var appliedZoom float32
	tt := ui.NewTester(func(c *ui.Context) {
		h.ApplyTheme(c, nil)
		appliedZoom = c.Zoom()
	}, 200, 120)
	tt.Frame()
	if appliedZoom != 1.25 {
		t.Fatalf("ApplyTheme applied c.Zoom() = %v, want 1.25", appliedZoom)
	}

	h.ResetZoom()
	tt.Frame()
	if appliedZoom != 1 {
		t.Fatalf("after ResetZoom c.Zoom() = %v, want 1", appliedZoom)
	}
}
