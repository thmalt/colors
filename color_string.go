package colors

func appendFormatHsl(buf []byte, h, s, l float64) []byte {
	if s < 0 {
		s = -s
		h = wrap360(h + 180)
	}
	return appendFormatHslLike(buf, h, s, l)
}
