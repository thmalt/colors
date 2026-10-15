package codegen

import (
	"github.com/thmalt/colors/gen/codegen/data"
	"github.com/thmalt/colors/gen/codegen/writer"
)

func genSpacePkgWhitePoint(ctx *Context, w *writer.GoWriter) {
	w.Begin("type WhitePoint struct ")
	w.LineWriteln("Name string")

	w.Separate()

	w.LineWriteln("X ", FloatType)
	w.LineWriteln("Y ", FloatType)
	w.LineWriteln("Z ", FloatType)
	w.End()

	w.Separate()

	w.BeginGroup("var ")

	for i, whitePoint := range ctx.WhitePoints {
		if i > 0 {
			w.Separate()
		}

		xyz := data.ChromaticityToXyz(whitePoint.X, whitePoint.Y)

		w.Begin(whitePoint.Name, " = WhitePoint")

		w.LineWritef("Name: %q,\n", whitePoint.Name)
		w.LineWritef("X:    %s,\n", formatFloat(xyz[0], shortest))
		w.LineWritef("Y:    %s,\n", formatFloat(xyz[1], shortest))
		w.LineWritef("Z:    %s,\n", formatFloat(xyz[2], shortest))

		w.End()
	}

	w.End()
}
