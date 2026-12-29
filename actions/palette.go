package actions

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

const codes = "0123456789abcdef"

type Palette struct {
	Name    string    `json:"name"`
	Code    string    `json:"code"`
	Colours [5]Colour `json:"colours"`
}

// Each character chooses the collection for one swatch, so a link also
// reproduces a palette assembled from locked colours.
func ComposePalette(code string) (Palette, bool) {
	palette := Palette{Code: code, Name: "Custom mix"}
	if len(code) != len(palette.Colours) {
		return Palette{}, false
	}

	for i := range len(code) {
		index := strings.IndexByte(codes, code[i])
		if index < 0 {
			return Palette{}, false
		}
		palette.Colours[i] = collections[index].colours[i]
	}

	if strings.Count(code, code[:1]) == len(code) {
		palette.Name = collections[strings.IndexByte(codes, code[0])].name
	}
	return palette, true
}

func (palette Palette) NextCollection() string {
	candidates := strings.Map(func(code rune) rune {
		if strings.ContainsRune(palette.Code, code) {
			return -1
		}
		return code
	}, codes)
	return string(candidates[rand.IntN(len(candidates))])
}

func (palette Palette) Stylesheet() string {
	var css strings.Builder
	css.WriteString(":root {\n")
	for i, colour := range palette.Colours {
		fmt.Fprintf(&css, "  --colour-%d: %s; /* %s */\n", i+1, colour.Hex, colour.Name)
	}
	css.WriteString("}\n")
	return css.String()
}
