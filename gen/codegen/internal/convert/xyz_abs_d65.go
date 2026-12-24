package convert

const (
	xyzAbsD65Scale    = 203.0
	xyzAbsD65InvScale = 1 / xyzAbsD65Scale
)

// XyzAbsD65ToXyzD65 converts Absolute XYZ D65 components to CIE XYZ D65.
//
//	x, y, z: [0, 1] (typical)
func XyzAbsD65ToXyzD65(x, y, z float64) (float64, float64, float64) {
	return x * xyzAbsD65InvScale, y * xyzAbsD65InvScale, z * xyzAbsD65InvScale
}

// XyzD65ToXyzAbsD65 converts CIE XYZ D65 components to Absolute XYZ D65.
//
//	x, y, z: [0, 1] (typical)
func XyzD65ToXyzAbsD65(x, y, z float64) (float64, float64, float64) {
	return x * xyzAbsD65Scale, y * xyzAbsD65Scale, z * xyzAbsD65Scale
}
