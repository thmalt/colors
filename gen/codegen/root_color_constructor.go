package codegen

import (
	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

func genRootPkgColorConstructors(ctx *Context, w *writer.GoWriter) {
	for _, space := range ctx.BuiltSpaces {
		// genRootPkgSpaceColorConstructor(ctx, w, space, false)
		// genRootPkgSpaceColorConstructor(ctx, w, space, true)
		genRootPkgSpaceColorConstructor(ctx, w, space)
	}
}

func genRootPkgSpaceColorConstructor(ctx *Context, w *writer.GoWriter, space *model.Space) {
	for _, withAlpha := range []bool{false, true} {
		alpha := "1"
		cmtExtra := ""
		funcName := space.Name
		params := space.ChannelIdent()

		if withAlpha {
			alpha = "alpha"
			cmtExtra = " with alpha"
			funcName += "Alpha"
			params = append(params, alpha)
		}

		paramsWithType := joinIdentsWithType(FloatType, params...)

		w.Separate()
		w.CommentFunc(func(w *writer.GoWriter) {
			w.Writef("%s returns a [Color] from %s components ([%s])%s.\n", funcName, space.DisplayName, w.Qual(ctx.SpacePkg, space.Name), cmtExtra)
			writeChannelComments(w, space)
			if withAlpha {
				w.LineWriteln("\talpha: [0, 1]")
			}
		})
		w.Func(funcName)
		w.FuncParams(paramsWithType)
		w.FuncResults("Color")
		w.FuncBody()
		w.Begin("return Color")
		w.LineWritef("space: %s,", w.Qual(ctx.SpacePkg, space.Name))
		for i, c := range space.Channels {
			w.LineWritef("c%d: ", i+1)
			if c.Circular {
				min, max := snapToAnchor(c.Min), snapToAnchor(c.Max)
				if min == 0 && max == 360 {
					w.Writef("wrap360(%s)", params[i])
				} else {
					w.Writef("wrap(%s, %s, %s)", params[i], formatFloat(min, shortest), formatFloat(max, shortest))
				}
			} else {
				w.Write(params[i])
			}
			w.Write(',')
		}
		w.LineWritef("alpha: %s,", alpha)
		w.End()
		w.End()

		for _, alias := range space.Aliases {
			if withAlpha {
				alias += "Alpha"
			}
			w.Separate()
			w.CommentFunc(func(w *writer.GoWriter) {
				w.Writef("%s returns a [Color] from %s components%s.\n", alias, space.DisplayName, cmtExtra)
				w.Writef("It is an alias for [%s].\n", funcName)
				writeChannelComments(w, space)
			})
			w.Func(alias)
			w.FuncParams(paramsWithType)
			w.FuncResults("Color")
			w.FuncBody()
			w.ReturnInline()
			w.WriteCall(funcName, params...)
			w.End()
		}
	}
}
