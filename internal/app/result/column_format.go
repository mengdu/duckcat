package result

import (
	"duckcat/internal/db"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

func parseColumnFont(value string) (string, bool) {
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 512 || strings.ContainsAny(value, "()") {
		return "", false
	}
	for _, family := range strings.Split(value, ",") {
		family = strings.TrimSpace(family)
		if len(family) > 0 && (family[0] == '\'' || family[0] == '"') {
			if len(family) < 2 || family[len(family)-1] != family[0] {
				return "", false
			}
			family = strings.TrimSpace(family[1 : len(family)-1])
		}
		if family == "" || strings.ContainsAny(family, "\"'") {
			return "", false
		}
	}
	return value, true
}

func parseColumnColor(value string) (ui.Color, bool) {
	value = strings.TrimSpace(value)
	names := map[string]string{"red": "#ff0000", "green": "#008000", "blue": "#0000ff", "black": "#000000", "white": "#ffffff", "gray": "#808080", "grey": "#808080", "yellow": "#ffff00", "orange": "#ffa500", "purple": "#800080", "pink": "#ffc0cb", "teal": "#008080", "cyan": "#00ffff", "magenta": "#ff00ff", "navy": "#000080", "lime": "#00ff00"}
	if hex, ok := names[strings.ToLower(value)]; ok {
		value = hex
	}
	if !strings.HasPrefix(value, "#") {
		return ui.Color{}, false
	}
	digits := value[1:]
	if len(digits) != 3 && len(digits) != 4 && len(digits) != 6 && len(digits) != 8 {
		return ui.Color{}, false
	}
	if _, err := strconv.ParseUint(digits, 16, 32); err != nil {
		return ui.Color{}, false
	}
	return ui.Hex(value), true
}

var columnNumberPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func formatColumnNumber(value any, dbType string, decimals int) (string, bool) {
	if value == nil {
		return "", false
	}
	raw := strings.TrimSpace(db.FormatExportValue(value, dbType))
	if len(raw) > 4096 || !columnNumberPattern.MatchString(raw) {
		return "", false
	}
	// Work with decimal text, not float64, to preserve BIGINT/DECIMAL precision.
	if index := strings.IndexAny(raw, "eE"); index >= 0 {
		exponent, err := strconv.Atoi(raw[index+1:])
		if err != nil || exponent < -1000 || exponent > 1000 {
			return "", false
		}
		if decimals < 0 {
			fraction := 0
			if dot := strings.IndexByte(raw[:index], '.'); dot >= 0 {
				fraction = index - dot - 1
			}
			decimals = max(0, fraction-exponent)
		}
	}
	if decimals >= 0 {
		number, ok := new(big.Rat).SetString(raw)
		if !ok {
			return "", false
		}
		raw = number.FloatString(decimals)
	}
	if strings.HasPrefix(raw, ".") {
		raw = "0" + raw
	}
	if strings.HasPrefix(raw, "-.") || strings.HasPrefix(raw, "+.") {
		raw = raw[:1] + "0" + raw[1:]
	}
	return formatGroupedNumber(raw), true
}

func formatColumnRelativeTime(value any, reference time.Time) (string, bool) {
	if reference.IsZero() {
		return "", false
	}
	var timestamp time.Time
	switch value := value.(type) {
	case time.Time:
		timestamp = value
	case string:
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02 15:04:05.999999999-07", "2006-01-02 15:04:05.999999999", "2006-01-02T15:04:05.999999999", "2006-01-02"} {
			parsed, err := time.ParseInLocation(layout, strings.TrimSpace(value), reference.Location())
			if err == nil {
				timestamp = parsed
				break
			}
		}
	default:
		return "", false
	}
	if timestamp.IsZero() {
		return "", false
	}
	seconds := float64(reference.Unix()) - float64(timestamp.Unix()) + float64(reference.Nanosecond()-timestamp.Nanosecond())/1e9
	if math.Abs(seconds) < 1 {
		return "just now", true
	}
	units := []struct {
		seconds float64
		name    string
	}{{365 * 86400, "year"}, {30 * 86400, "month"}, {86400, "day"}, {3600, "hour"}, {60, "minute"}, {1, "second"}}
	for _, unit := range units {
		if math.Abs(seconds) >= unit.seconds {
			count := int64(math.Abs(seconds) / unit.seconds)
			name := unit.name
			if count != 1 {
				name += "s"
			}
			if seconds < 0 {
				return fmt.Sprintf("in %d %s", count, name), true
			}
			return fmt.Sprintf("%d %s ago", count, name), true
		}
	}
	return "just now", true
}
