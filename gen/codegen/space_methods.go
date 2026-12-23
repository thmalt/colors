package codegen

import "colors.thma.dev/gen/codegen/writer"

func genSpacePkgMethods(ctx *Context, w *writer.GoWriter) {
	w.Separate()
	w.Comment("HasGamut reports whether the color space has a defined gamut.")
	// func (s Space) HasGamut() bool
	w.Method("s Space", "HasGamut")
	w.FuncResults("bool")
	w.FuncBody()

	w.Switch("s")
	sub := w.SubWriter()
	count := 0
	for _, space := range ctx.BuiltSpaces {
		if space.HasGamut {
			if count > 0 {
				if count%4 == 0 {
					sub.Write(",")
					sub.Indent()
				} else {
					sub.Write(", ")
				}
			}
			count++
			sub.Write(w.Qual(ctx.SpacePkg, space.Name))
		}
	}
	w.Case(sub.Bytes())
	w.Return(true)
	w.Default()
	w.Return(false)
	w.End()

	w.End()
}
