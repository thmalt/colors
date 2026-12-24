package codegen

import (
	"colors.thma.dev/gen/codegen/writer"
)

func genRootPkgClamp(ctx *Context, w *writer.GoWriter) {
	w.Separate()
	// func (c Color) Clamp() Color
	w.Comment("Clamp clamps the color channels to the valid range of the color space.")
	w.Method("c Color", "Clamp")
	w.FuncResults("Color")
	w.FuncBody()
	w.LineWrite("c.clampPtr()")
	w.Return("c")
	w.End()

	w.Separate()
	// func (c *Color) clampPtr()
	w.Method("c *Color", "clampPtr")
	w.FuncBody()
	w.LineWriteln("c.alpha = clamp01(c.alpha)")
	w.Separate()
	w.Switch("c.space")
	sub := w.SubWriter()
	groups := rootPkgClampGroup(ctx, sub)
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
		w.Write(group.Key)
	}
	w.End()
	w.End()
}

func rootPkgClampGroup(ctx *Context, w *writer.GoWriter) []groupSpaceValue {
	defer w.Reset()

	gs := newGroupSpace()
	for i, space := range ctx.BuiltSpaces {
		w.Reset()

		count := 0
		for j, ch := range space.Channels {
			if ch.Unrestricted {
				continue
			}

			w.LineWritef("c.c%d = ", j+1)

			min := snapToAnchor(ch.Min)
			max := snapToAnchor(ch.Max)

			if ch.Circular {
				if min == 0 && max == 360 {
					w.Writef("wrap360(c.c%d)\n", j+1)
				} else {
					w.Writef("wrap(c.c%d, %s, %s)\n", j+1, formatFloat(min, shortest), formatFloat(max, shortest))
				}
			} else if min == 0 && max == 1 {
				w.Writef("clamp01(c.c%d)\n", j+1)
			} else {
				w.Writef("clamp(c.c%d, %s, %s)\n", j+1, formatFloat(min, shortest), formatFloat(max, shortest))
			}

			count++
		}
		if w.Len() > 0 {
			gs.Append(string(w.Bytes()), count, i, space)
		}
	}

	return gs.Slice()
}
