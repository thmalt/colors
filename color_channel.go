package colors

import "colors.thma.dev/space"

// Channel returns the channel value at the given zero-based index
// in the order defined by the color's [space.Space].
// Alpha is not included.
// The returned boolean reports whether the index is valid.
func (c Color) Channel(index int) (float64, bool) {
	return c.channel(index)
}

// ChannelByIdent returns the channel value identified by ch.
// The alpha channel is also supported.
// The returned boolean reports whether the channel is available.
func (c Color) ChannelByIdent(ch space.ChIdent) (float64, bool) {
	if ch == space.ChIdentAlpha {
		return c.alpha, true
	}
	return c.channel(c.space.ChIndex(ch))
}

// ChannelByName returns the channel value identified by name.
// The alpha channel is also supported.
// The returned boolean reports whether the channel is available.
func (c Color) ChannelByName(name string) (float64, bool) {
	return c.ChannelByIdent(space.LookupChIdent(name))
}

// SetChannel sets the channel value at the given zero-based index
// in the order defined by the color's [space.Space].
// Alpha is not included. Hue values are normalized to [0, 360).
// It reports whether the channel was successfully set.
func (c *Color) SetChannel(index int, v float64) bool {
	if index < 0 || index >= c.space.ChannelCount() {
		return false
	}

	if index == c.space.HueIndex() {
		v = wrap360(v)
	}

	return c.setChannel(index, v)
}

// SetChannelByIdent sets the channel value identified by ch.
// Hue values are normalized to [0, 360), and alpha values
// are clamped to [0, 1]. Other channel values are not clamped.
// It reports whether the channel was successfully set.
func (c *Color) SetChannelByIdent(ch space.ChIdent, v float64) bool {
	if ch == space.ChIdentAlpha {
		c.SetAlpha(v)
		return true
	}

	if ch == space.ChIdentH {
		v = wrap360(v)
	}

	return c.setChannel(c.space.ChIndex(ch), v)
}

// SetChannelByName sets the channel value identified by name,
// following the same rules as [Color.SetChannelByIdent].
// It reports whether the channel was successfully set.
func (c *Color) SetChannelByName(name string, v float64) bool {
	return c.SetChannelByIdent(space.LookupChIdent(name), v)
}

func (c Color) channel(index int) (float64, bool) {
	switch index {
	case 0:
		return c.c1, true
	case 1:
		return c.c2, true
	case 2:
		return c.c3, true
	default:
		return 0, false
	}
}

func (c *Color) setChannel(index int, v float64) bool {
	switch index {
	case 0:
		c.c1 = v
	case 1:
		c.c2 = v
	case 2:
		c.c3 = v
	default:
		return false
	}
	return true
}

// AppendChannels appends the color channels to dst and returns the resulting slice.
func (c Color) AppendChannels(dst []float64) []float64 {
	switch c.ChannelCount() {
	case 1:
		return append(dst, c.c1)
	case 2:
		return append(dst, c.c1, c.c2)
	case 3:
		return append(dst, c.c1, c.c2, c.c3)
	default:
		return dst
	}
}

// Channels returns the channel values of c in the order defined by its [space.Space].
func (c Color) Channels() []float64 {
	switch c.ChannelCount() {
	case 1:
		return []float64{c.c1}
	case 2:
		return []float64{c.c1, c.c2}
	case 3:
		return []float64{c.c1, c.c2, c.c3}
	default:
		return nil
	}
}
