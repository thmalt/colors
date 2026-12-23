package codegen

import (
	"colors.thma.dev/gen/codegen/writer"
)

func genRootPkgGamut(ctx *Context, w *writer.GoWriter) {
	genRootPkgInGamut(ctx, w)
}

func genRootPkgInGamut(ctx *Context, w *writer.GoWriter) {
	w.Separate()
	w.Comment(
		"InGamut reports whether the color is within the gamut of the specified color space.\n",
		"It returns [false] if the color cannot be converted to that color space.",
	)
	w.Method("c Color", "InGamut")
	w.FuncParams("dst ", w.Qual(ctx.SpacePkg, "Space"))
	w.FuncResults("bool")
	w.FuncBody()
	w.LineWrite("const eps = ", 1e-07)
	w.Separate()
	w.If("!c.toPtr(dst)")
	w.Return(false)
	w.End()
	w.Separate()
	w.Switch("dst")

	sub := w.SubWriter()
	groups := rootPkgInGamutGroup(ctx, sub, "eps")
	for _, group := range groups {
		sub.Reset()

		for i, s := range group.Spaces {
			if i > 0 {
				if i%4 == 0 {
					sub.Write(",")
					sub.Indent()
				} else {
					sub.Write(", ")
				}
			}
			sub.Write(w.Qual(ctx.SpacePkg, s.Name))
		}

		w.Case(sub.Bytes())
		w.Return(group.Key)
	}

	w.Default()
	w.Return(false)
	w.End()
	w.End()
}

func rootPkgInGamutGroup(ctx *Context, w *writer.GoWriter, eps string) []groupSpaceValue {
	defer w.Reset()

	gs := newGroupSpace()
	for i, space := range ctx.BuiltSpaces {
		w.Reset()
		count := 0
		if space.HasGamut {
			for j, ch := range space.Channels {
				if ch.Unrestricted || ch.Circular {
					continue
				}

				if count > 0 {
					w.Write(" && ")
				}

				w.Write(
					"c.c", j+1, " >= ", formatGamutBound(ch.Min, eps, true), " && ",
					"c.c", j+1, " <= ", formatGamutBound(ch.Max, eps, false),
				)

				count++
			}
		}
		if count == 0 {
			w.Write(true)
		}
		gs.Append(string(w.Bytes()), count, i, space)
	}

	return gs.Slice()
}

func formatGamutBound(v float64, eps string, lower bool) string {
	v = snapToAnchor(v)
	if v == 0 {
		if lower {
			return "-" + eps
		}
		return eps
	}

	if v < 0 {
		return formatFloat(v, shortest) + "-" + eps
	}
	return formatFloat(v, shortest) + "+" + eps
}
