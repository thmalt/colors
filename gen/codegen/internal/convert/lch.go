package convert

import "math"

// LxyToLch converts Lxy Cartesian coordinates to LCh polar coordinates.
// This conversion only changes the coordinate representation; it does not
// involve chromatic adaptation or any other color-space transformation.
func LxyToLch(l, x, y float64) (float64, float64, float64) {
	const radToDeg = 180 / math.Pi

	c := math.Sqrt(x*x + y*y)

	h := math.Atan2(y, x) * radToDeg
	if h < 0 {
		h += 360
	}
	if h >= 360 || h == 0 {
		h = 0
	}

	return l, c, h
}

// LchToLxy converts LCh polar coordinates to Lxy Cartesian coordinates.
// This conversion only changes the coordinate representation; it does not
// involve chromatic adaptation or any other color-space transformation.
func LchToLxy(l, c, h float64) (float64, float64, float64) {
	const degToRad = math.Pi / 180
	sin, cos := math.Sincos(h * degToRad)
	return l, c * cos, c * sin
}
