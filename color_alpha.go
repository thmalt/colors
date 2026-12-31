package colors

// Alpha returns the alpha value.
func (c Color) Alpha() float64 {
	return c.alpha
}

// Alpha8 returns the alpha value as an 8-bit value in the range [0, 255].
func (c Color) Alpha8() uint8 {
	return uint8(clamp01(c.alpha)*maxUint8 + 0.5)
}

// SetAlpha sets the alpha channel to the given value, clamped to [0, 1].
func (c *Color) SetAlpha(alpha float64) {
	c.alpha = clamp01(alpha)
}

// SetAlpha8 sets the alpha channel from an 8-bit value.
func (c *Color) SetAlpha8(alpha uint8) {
	c.alpha = float64(alpha) * invMaxUint8
}

// WithAlpha returns a copy of [Color] with the specified alpha value.
// Alpha values in the range [0, 1].
func (c Color) WithAlpha(alpha float64) Color {
	c.SetAlpha(alpha)
	return c
}

// WithAlpha8 returns a copy of [Color] with the specified 8-bit alpha value
// in the range [0, 255].
func (c Color) WithAlpha8(alpha uint8) Color {
	c.SetAlpha8(alpha)
	return c
}

// IsTransparent reports whether the color is fully transparent.
func (c Color) IsTransparent() bool {
	return c.alpha <= 0
}

// IsOpaque reports whether the color is fully opaque.
func (c Color) IsOpaque() bool {
	return c.alpha >= 1
}

// Opaque returns a copy of [Color] with its alpha set to 1.
func (c Color) Opaque() Color {
	c.alpha = 1
	return c
}
