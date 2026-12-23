package data

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"slices"
	"strconv"
	"strings"
)

type NamedColor struct {
	Name       string
	R, G, B, A uint8

	lower string
}

func (nc *NamedColor) Lower() string {
	if nc.lower == "" {
		nc.lower = strings.ToLower(nc.Name)
	}
	return nc.lower
}

const namedColorFilePrefix = "named-color"

//go:embed *.json
var namedColorFS embed.FS

var NamedColors = loadNamedColors()

func loadNamedColors() []NamedColor {
	entries, err := namedColorFS.ReadDir(".")
	if err != nil {
		return nil
	}

	var result []NamedColor

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), namedColorFilePrefix) {
			continue
		}

		r, err := namedColorFS.Open(entry.Name())
		if err != nil {
			continue
		}

		out, err := loadNamedColor(r)
		if err != nil {
			log.Printf("named_color: load %q: %v", entry.Name(), err)
		}
		result = append(result, out...)
	}

	seen := make(map[string][4]uint8, len(result))
	out := result[:0]
	for _, v := range result {
		lower := v.Lower()
		rgba := [4]uint8{v.R, v.G, v.B, v.A}

		if prev, ok := seen[lower]; ok {
			if rgba != prev {
				log.Printf("named_color: duplicate name %q with different RGBA: existing %v, new %v\n", lower, prev, rgba)
			}
			continue
		}
		seen[lower] = rgba
		out = append(out, v)
	}
	result = out

	slices.SortFunc(result, func(a, b NamedColor) int {
		return strings.Compare(a.Name, b.Name)
	})

	return result
}

func loadNamedColor(r io.Reader) ([]NamedColor, error) {
	dec := json.NewDecoder(r)

	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object at the top level")
	}

	var out []NamedColor
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name := tok.(string)

		var value string
		if err := dec.Decode(&value); err != nil {
			return nil, fmt.Errorf("color %q: %w", name, err)
		}

		r, g, b, a, err := parseRGBA(value)
		if err != nil {
			return nil, fmt.Errorf("color %q: %w", name, err)
		}
		out = append(out, NamedColor{Name: name, R: r, G: g, B: b, A: a})
	}
	return out, nil
}

func parseRGBA(s string) (r, g, b, a uint8, err error) {
	parts := strings.Fields(s)

	if len(parts) != 3 && len(parts) != 4 {
		err = fmt.Errorf("want 3 or 4 values, got %d", len(parts))
		return
	}

	r, err = parseU8(parts[0])
	if err != nil {
		return
	}
	g, err = parseU8(parts[1])
	if err != nil {
		return
	}
	b, err = parseU8(parts[2])
	if err != nil {
		return
	}

	a = 255
	if len(parts) > 3 {
		a, err = parseU8(parts[2])
		if err != nil {
			return
		}
	}

	return
}

func parseU8(s string) (uint8, error) {
	v, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return 0, err
	}
	return uint8(v), nil
}
