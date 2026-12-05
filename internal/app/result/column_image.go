package result

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"image"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const maxColumnImageBytes = 8 << 20

type columnImageEntry struct {
	source  ui.ImageSource
	err     error
	loading bool
	used    uint64
	bytes   int64
}

// Owned by the UI thread; workers return immutable image data through DispatchFor.
type columnImageCache struct {
	entries map[[32]byte]*columnImageEntry
	active  int
	clock   uint64
	bytes   int64
}

func columnImageData(value any) ([]byte, bool) {
	switch value := value.(type) {
	case string:
		value = strings.TrimSpace(value)
		if len(value) > maxColumnImageBytes*2 {
			return nil, false
		}
		if strings.HasPrefix(value, "data:image/") {
			return []byte(value), true
		}
		u, err := url.Parse(value)
		return []byte(value), err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
	case []byte:
		return value, len(value) > 0 && len(value) <= maxColumnImageBytes
	}
	return nil, false
}

func (a *Module) columnImage(value any, services ui.Services) *columnImageEntry {
	data, ok := columnImageData(value)
	if !ok {
		return nil
	}
	cache := &a.images
	if cache.entries == nil {
		cache.entries = make(map[[32]byte]*columnImageEntry)
	}
	key := sha256.Sum256(data)
	cache.clock++
	if entry := cache.entries[key]; entry != nil {
		entry.used = cache.clock
		return entry
	}
	// A view can be built before its window is attached. Leave the request
	// uncached so the next build can start it once dispatch is available.
	if a.MainWindow == nil && a.DispatchOverride == nil {
		return &columnImageEntry{loading: true}
	}
	// Visible cells retry when an outstanding load completes and redraws.
	if cache.active >= 4 {
		return nil
	}
	if len(cache.entries) >= 64 {
		var oldest [32]byte
		age := ^uint64(0)
		for key, entry := range cache.entries {
			if !entry.loading && entry.used < age {
				oldest, age = key, entry.used
			}
		}
		if age == ^uint64(0) {
			return nil
		}
		delete(cache.entries, oldest)
		cache.recountBytes()
	}
	entry := &columnImageEntry{loading: true, used: cache.clock}
	cache.entries[key] = entry
	cache.active++
	window := a.MainWindow
	go func() {
		source, err := loadColumnImage(value)
		a.DispatchFor(window, func() {
			cache.active--
			entry.source, entry.err, entry.loading = source, err, false
			w, h := ui.ImageSize(source)
			entry.bytes = int64(w) * int64(h) * 4
			cache.recountBytes()
			for cache.bytes > 64<<20 && len(cache.entries) > 1 {
				var oldest [32]byte
				age := ^uint64(0)
				for key, candidate := range cache.entries {
					if candidate != entry && !candidate.loading && candidate.used < age {
						oldest, age = key, candidate.used
					}
				}
				if age == ^uint64(0) {
					break
				}
				delete(cache.entries, oldest)
				cache.recountBytes()
			}
			services.Invalidate()
		})
	}()
	return entry
}

func (cache *columnImageCache) recountBytes() {
	cache.bytes = 0
	for _, entry := range cache.entries {
		cache.bytes += entry.bytes
	}
}

func loadColumnImage(value any) (ui.ImageSource, error) {
	var data []byte
	switch value := value.(type) {
	case []byte:
		data = value
	case string:
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, "data:image/") {
			header, encoded, ok := strings.Cut(value, ",")
			if !ok || !strings.HasSuffix(header, ";base64") {
				return nil, errors.New("invalid image data URL")
			}
			var err error
			data, err = base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return nil, err
			}
		} else {
			client := &http.Client{Timeout: 10 * time.Second}
			response, err := client.Get(value)
			if err != nil {
				return nil, err
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				return nil, errors.New("image request failed")
			}
			data, err = io.ReadAll(io.LimitReader(response.Body, maxColumnImageBytes+1))
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, errors.New("unsupported image value")
	}
	if len(data) > maxColumnImageBytes {
		return nil, errors.New("image exceeds size limit")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > 16_000_000/config.Height {
		return nil, errors.New("image dimensions exceed limit")
	}
	return ui.DecodeBitmap(data)
}

type imageHoverState struct {
	source ui.ImageSource
	since  time.Time
}

func (a *Module) imageHoverPreview(c *ui.Context, anchor ui.Element, source ui.ImageSource) {
	hover := ui.Local(anchor, "image-preview-hover", func() imageHoverState { return imageHoverState{} })
	if source == nil {
		return
	}
	hovered := anchor.Hovered()
	if !hovered {
		hover.since = time.Time{}
	} else if hover.since.IsZero() || hover.source != source {
		hover.source, hover.since = source, c.Now()
	}
	remaining := 800*time.Millisecond - c.Now().Sub(hover.since)
	if hovered && remaining > 0 {
		c.After(remaining)
	}
	// Apply our delay to each image, including when moving from another tip.
	// TooltipBase handles overlay placement, mouse exit, clicks and Escape.
	theme := c.Theme()
	delay := theme.TooltipDelay
	theme.TooltipDelay = 800 * time.Millisecond
	defer func() { theme.TooltipDelay = delay }()
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		if !hovered || remaining > 0 {
			tip.Hidden(true)
			return
		}
		windowW, windowH := c.Size()
		width, height := ui.ImageSize(source)
		scale := min(max(float32(1), min(float32(360), windowW-32))/width, max(float32(1), min(float32(280), windowH-32))/height)
		palette := a.CurrentPalette()
		tip.Padding(6).Radius(6).Background(palette.Chrome).Border(1, palette.Border).
			Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.2)).Label("Image preview").Children(func() {
			ui.Image(c, source).Size(width*scale, height*scale).Fit(ui.Contain).Label("Full image preview")
		})
	})
}
