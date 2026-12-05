package db

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var geometryNames = []string{
	"",
	"POINT",
	"LINESTRING",
	"POLYGON",
	"MULTIPOINT",
	"MULTILINESTRING",
	"MULTIPOLYGON",
	"GEOMETRYCOLLECTION",
}

type wkbReader struct {
	data   []byte
	offset int
}

func (r *wkbReader) readByte() (byte, error) {
	if r.offset >= len(r.data) {
		return 0, errors.New("unexpected end of WKB")
	}
	b := r.data[r.offset]
	r.offset++
	return b, nil
}

func (r *wkbReader) readUint32(littleEndian bool) (uint32, error) {
	if r.offset+4 > len(r.data) {
		return 0, errors.New("unexpected end of WKB uint32")
	}
	var v uint32
	if littleEndian {
		v = binary.LittleEndian.Uint32(r.data[r.offset : r.offset+4])
	} else {
		v = binary.BigEndian.Uint32(r.data[r.offset : r.offset+4])
	}
	r.offset += 4
	return v, nil
}

func (r *wkbReader) readFloat64(littleEndian bool) (float64, error) {
	if r.offset+8 > len(r.data) {
		return 0, errors.New("unexpected end of WKB float64")
	}
	var bits uint64
	if littleEndian {
		bits = binary.LittleEndian.Uint64(r.data[r.offset : r.offset+8])
	} else {
		bits = binary.BigEndian.Uint64(r.data[r.offset : r.offset+8])
	}
	r.offset += 8
	return math.Float64frombits(bits), nil
}

type parsedGeometry struct {
	geomType   uint32
	dimensions string
	body       string
	text       string
}

func (r *wkbReader) readGeometry(depth int) (parsedGeometry, error) {
	if depth > 64 {
		return parsedGeometry{}, errors.New("geometry nesting is too deep")
	}
	byteOrder, err := r.readByte()
	if err != nil {
		return parsedGeometry{}, err
	}
	if byteOrder != 0 && byteOrder != 1 {
		return parsedGeometry{}, errors.New("invalid WKB byte order")
	}
	littleEndian := byteOrder == 1

	encodedType, err := r.readUint32(littleEndian)
	if err != nil {
		return parsedGeometry{}, err
	}

	typeCode := encodedType & 0x1fffffff
	dimensionCode := typeCode / 1000
	if dimensionCode > 3 {
		return parsedGeometry{}, errors.New("unsupported WKB geometry type")
	}
	geomType := typeCode % 1000
	if int(geomType) >= len(geometryNames) || geometryNames[geomType] == "" {
		return parsedGeometry{}, errors.New("unsupported WKB geometry type")
	}
	name := geometryNames[geomType]

	hasZ := (encodedType&0x80000000) != 0 || dimensionCode == 1 || dimensionCode == 3
	hasM := (encodedType&0x40000000) != 0 || dimensionCode == 2 || dimensionCode == 3
	dimensions := ""
	switch {
	case hasZ && hasM:
		dimensions = " ZM"
	case hasZ:
		dimensions = " Z"
	case hasM:
		dimensions = " M"
	}

	coordSize := 2
	if hasZ {
		coordSize++
	}
	if hasM {
		coordSize++
	}
	if (encodedType & 0x20000000) != 0 {
		// WKT omits the EWKB SRID.
		if _, err := r.readUint32(littleEndian); err != nil {
			return parsedGeometry{}, err
		}
	}

	readCoordinate := func(allowEmpty bool) (string, error) {
		coords := make([]float64, coordSize)
		allNaN := true
		for i := range coordSize {
			v, err := r.readFloat64(littleEndian)
			if err != nil {
				return "", err
			}
			coords[i] = v
			if !math.IsNaN(v) {
				allNaN = false
			}
		}
		if allowEmpty && allNaN {
			return "EMPTY", nil
		}
		parts := make([]string, coordSize)
		for i, v := range coords {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return "", errors.New("invalid WKB coordinate")
			}
			parts[i] = strconv.FormatFloat(v, 'g', -1, 64)
		}
		return strings.Join(parts, " "), nil
	}

	readList := func(minBytes int, readItem func() (string, error)) ([]string, error) {
		count, err := r.readUint32(littleEndian)
		if err != nil {
			return nil, err
		}
		remaining := len(r.data) - r.offset
		if int(count) > remaining/minBytes {
			return nil, errors.New("invalid WKB item count")
		}
		items := make([]string, count)
		for i := range int(count) {
			item, err := readItem()
			if err != nil {
				return nil, err
			}
			items[i] = item
		}
		return items, nil
	}

	wrap := func(items []string) string {
		if len(items) == 0 {
			return "EMPTY"
		}
		return "(" + strings.Join(items, ", ") + ")"
	}

	readLine := func() (string, error) {
		items, err := readList(coordSize*8, func() (string, error) {
			return readCoordinate(false)
		})
		if err != nil {
			return "", err
		}
		return wrap(items), nil
	}

	var body string
	switch geomType {
	case 1:
		coord, err := readCoordinate(true)
		if err != nil {
			return parsedGeometry{}, err
		}
		if coord == "EMPTY" {
			body = coord
		} else {
			body = "(" + coord + ")"
		}
	case 2:
		body, err = readLine()
		if err != nil {
			return parsedGeometry{}, err
		}
	case 3:
		rings, err := readList(4, readLine)
		if err != nil {
			return parsedGeometry{}, err
		}
		body = wrap(rings)
	default:
		members, err := readList(5, func() (string, error) {
			child, err := r.readGeometry(depth + 1)
			if err != nil {
				return "", err
			}
			if geomType == 7 {
				return child.text, nil
			}
			if child.geomType != geomType-3 || child.dimensions != dimensions {
				return "", errors.New("invalid WKB multi-geometry member")
			}
			return child.body, nil
		})
		if err != nil {
			return parsedGeometry{}, err
		}
		body = wrap(members)
	}

	sep := ""
	if body == "EMPTY" {
		sep = " "
	}
	return parsedGeometry{
		geomType:   geomType,
		dimensions: dimensions,
		body:       body,
		text:       fmt.Sprintf("%s%s%s%s", name, dimensions, sep, body),
	}, nil
}

// FormatGeometry decodes WKB/EWKB bytes into Well-Known Text (WKT).
func FormatGeometry(data []byte) (string, bool) {
	if len(data) < 5 {
		return "", false
	}
	r := &wkbReader{data: data}
	geom, err := r.readGeometry(0)
	if err != nil || r.offset != len(data) {
		return "", false
	}
	return geom.text, true
}
