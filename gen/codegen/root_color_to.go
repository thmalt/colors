package codegen

import "colors.thma.dev/gen/codegen/writer"

func genRootPkgColorToPtr(ctx *Context, w *writer.GoWriter) {
	spaceType := w.Qual(ctx.SpacePkg, "Space")

	w.Separate()
	w.Comment("To converts the color to the destination color space.")
	// func (c Color) To(dst space.Space) Color
	w.Method("c Color", "To")
	w.FuncParams("dst ", spaceType)
	w.FuncResults("Color")
	w.FuncBody()
	w.LineWrite("c.toPtr(dst)")
	w.Return("c")
	w.End()

	w.Separate()
	w.Comment(
		"TryTo converts the color to destination color space\n",
		"and reports whether the conversion succeeded.",
	)
	// func (c Color) TryTo(dst space.Space) (Color, bool)
	w.Method("c Color", "TryTo")
	w.FuncParams("dst ", spaceType)
	w.FuncResults("Color, bool")
	w.FuncBody()
	w.LineWrite("ok := c.toPtr(dst)")
	w.Return("c, ok")
	w.End()

	w.Separate()
	w.Comment(
		"ConvertTo converts the color to the specified color space in place.\n",
		"It returns false if the color or destination color space is invalid.\n",
		"If conversion fails, the color remains unchanged.",
	)
	// func (c *Color) ConvertTo(dst space.Space) bool
	w.Method("c *Color", "ConvertTo")
	w.FuncParams("dst ", spaceType)
	w.FuncResults("bool")
	w.FuncBody()
	w.Return("c.toPtr(dst)")
	w.End()

	w.Separate()
	w.Comment(
		"toPtr converts the color to the specified color space in place\n",
		"and reports whether the conversion succeeded.",
	)
	// func (c *Color) toPtr(dst space.Space) bool
	w.Method("c *Color", "toPtr")
	w.FuncParams("dst ", spaceType)
	w.FuncResults("bool")
	w.FuncBody()
	w.If("!c.space.IsValid()")
	w.Return(false)
	w.End()
	w.Separate()
	w.If("c.space == dst")
	w.Return(true)
	w.End()
	w.Separate()
	w.Switch("dst")
	temp := make([]string, ctx.MaxChannelCount)
	for _, space := range ctx.BuiltSpaces {
		spaceIdent := w.Qual(ctx.SpacePkg, space.Name)
		channelCount := space.ChannelCount()
		w.Case(spaceIdent)
		w.LineWriteJoin(appendVars(temp[:0], "c.c", channelCount), ", ")
		w.Writeln(" = c.", colorConvertPrivatePtrMethodName(space.Name), "()")
		for i := channelCount; i < ctx.MaxChannelCount; i++ {
			w.LineWriteln("c.c", i+1, " = 0")
		}
		w.LineWriteln("c.space = ", spaceIdent)
		w.Return(true)
	}
	w.Default()
	w.Return(false)
	w.End()
	w.End()
}
