package colors

import "colors.thma.dev/space"

// MapToGamut maps the color to the gamut of the specified color space.
// It returns the original color if mapping fails.
func MapToGamut(c Color, dst space.Space) Color {
	c, _ = tryMapToGamutOklch(c, dst)
	return c
}

// MapToGamut maps the color to the gamut of the specified color space.
// It returns the original color if mapping fails.
func (c Color) MapToGamut(dst space.Space) Color {
	return MapToGamut(c, dst)
}

// TryMapToGamut maps the color to the gamut of the specified color space
// and reports whether the mapping succeeded.
func TryMapToGamut(c Color, dst space.Space) (Color, bool) {
	return tryMapToGamutOklch(c, dst)
}

// TryMapToGamut maps the color to the gamut of the specified color space
// and reports whether the mapping succeeded.
func (c Color) TryMapToGamut(dst space.Space) (Color, bool) {
	return TryMapToGamut(c, dst)
}

func tryMapToGamutOklch(c Color, dst space.Space) (Color, bool) {
	needConvert := c.space != dst

	if !needConvert && c.InGamut(dst) {
		return c, true
	} else if d, ok := c.TryTo(dst); ok && d.InGamut(dst) {
		return d, true
	}

	lightness, chroma, hue := c.oklchPtr()

	color := OklchAlpha(lightness, 0, hue, c.alpha)

	if needConvert && !color.toPtr(dst) {
		return c, false
	}

	if !color.InGamut(dst) {
		color.clampPtr()
		return color, true
	}

	low, high := 0.0, chroma

	for range 20 {
		mid := (low + high) * 0.5

		color.space = space.Oklch
		color.c1, color.c2, color.c3 = lightness, mid, hue

		if needConvert && !color.toPtr(dst) {
			return c, false
		}

		if color.InGamut(dst) {
			low = mid
		} else {
			high = mid
		}
	}

	color.space = space.Oklch
	color.c1, color.c2, color.c3 = lightness, low, hue

	if needConvert && !color.toPtr(dst) {
		return c, false
	}

	color.clampPtr()
	return color, true
}
