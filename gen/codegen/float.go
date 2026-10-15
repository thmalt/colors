package codegen

import (
	"bytes"
	"math"
	"strconv"
)

const shortest = -1
const anchorEps = 1e-15

func snapToAnchor(x float64) float64 {
	switch {
	case math.Abs(x) < anchorEps:
		return 0
	case math.Abs(x-1) < anchorEps:
		return 1
	case math.Abs(x+1) < anchorEps:
		return -1
	}
	return x
}

func appendFloat(dst []byte, x float64, prec int) []byte {
	switch x {
	case 0:
		return append(dst, '0')
	case 1:
		return append(dst, '1')
	case -1:
		return append(dst, "-1"...)
	}

	start := len(dst)
	dst = strconv.AppendFloat(dst, x, 'f', prec, 64)

	// Trim trailing zeros and the decimal point.
	if bytes.IndexByte(dst[start:], '.') >= 0 {
		n := len(dst)
		for n > start && dst[n-1] == '0' {
			n--
		}
		if n > start && dst[n-1] == '.' {
			n--
		}
		dst = dst[:n]
	}

	// Normalize negative zero.
	if string(dst[start:]) == "-0" {
		dst = append(dst[:start], '0')
	}

	return dst
}

func formatFloat(x float64, prec int) string {
	var buf [32]byte
	return string(appendFloat(buf[:0], x, prec))
}

func clamp(x, lo, hi float64) float64 {
	return min(max(x, lo), hi)
}

func clamp01(x float64) float64 {
	return min(max(x, 0), 1)
}

func wrap(x, lo, hi float64) float64 {
	r := hi - lo
	t := x - lo
	t -= math.Floor(t/r) * r
	if t < 0 {
		t += r
	}
	if t >= r || t == 0 {
		return lo
	}
	if res := lo + t; res < hi {
		return res
	}
	return lo
}

func wrap01(x float64) float64 {
	r := x - math.Floor(x)
	if r >= 1 || r == 0 {
		return 0
	}
	return r
}

func wrap360(x float64) float64 {
	if x > 0 && x < 360 {
		return x
	}
	r := x - 360*math.Floor(x/360)
	if r < 0 {
		r += 360
	}
	if r >= 360 || r == 0 {
		return 0
	}
	return r
}
