package convert

// LabD65ToXyzD65 converts CIE Lab D65 components to CIE XYZ D65.
//
//	l: [0, 100]
//	a, b: [-125, 125] (typical)
func LabD65ToXyzD65(l, a, b float64) (x, y, z float64) {
	fy := (l + 16) * labInv116
	fx := fy + a*labInv500
	fz := fy - b*labInv200

	x = d65X * labInvF(fx)
	y = d65Y * labInvF(fy)
	z = d65Z * labInvF(fz)

	return
}

// XyzD65ToLabD65 converts CIE XYZ D65 components to CIE Lab D65.
//
//	x, y, z: [0, 1] (typical)
func XyzD65ToLabD65(x, y, z float64) (l, a, b float64) {
	fx := labF(x * d65InvX)
	fy := labF(y * d65InvY)
	fz := labF(z * d65InvZ)

	l = 116*fy - 16
	a = 500 * (fx - fy)
	b = 200 * (fy - fz)

	return
}
