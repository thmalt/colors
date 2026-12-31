package codegen

import (
	"log"
	"math"

	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

func GenerateSpacePkg(ctx *Context) {
	pkg := ctx.SpacePkg
	if !pkg.IsValid() {
		log.Fatalf("codegen: space: invalid package %+v", pkg)
	}

	w := newWriter(ctx, pkg)

	emitGoFile(ctx, w, pkg.Name, func(w *writer.GoWriter) {
		w.Import("strconv")

		genSpacePkgSpace(ctx, w)
		genSpacePkgLookupFunc(ctx, w)
	})

	emitGoFile(ctx, w, pkg.Name+"_info", func(w *writer.GoWriter) {
		genSpacePkgSpaceInfo(ctx, w)
	})

	emitGoFile(ctx, w, pkg.Name+"_table", func(w *writer.GoWriter) {
		genSpacePkgTables(ctx, w)
	})

	emitGoFile(ctx, w, pkg.Name+"_methods", func(w *writer.GoWriter) {
		genSpacePkgMethods(ctx, w)
	})

	emitGoFile(ctx, w, "channel", func(w *writer.GoWriter) {
		w.Import(
			"strconv",
			"/internal/ascii",
		)
		genSpacePkgChannelIdent(ctx, w)
	})

	emitGoFile(ctx, w, "whitepoint", func(w *writer.GoWriter) {
		genSpacePkgWhitePoint(ctx, w)
	})
}

const (
	nameInvalid = "Invalid"
	nameFirst   = "First"
	nameLast    = "Last"
	nameLen     = "Len"
)

func genSpacePkgSpace(ctx *Context, w *writer.GoWriter) {
	w.LineWriteln("type Space uint", uintBitsForValue(len(ctx.BuiltSpaces)))

	w.Separate()
	w.BeginGroup("const ")
	w.Comment(nameInvalid, " is the zero value of [Space]. It does not identify a color space,")
	w.Comment("so a zero-initialized value is never mistaken for a valid one.")
	w.LineWriteln(nameInvalid, " Space = iota")

	w.Separate()
	var firstSpace, lastSpace string

	var aliasSpaces []*model.Space

	for i, space := range ctx.BuiltSpaces {
		if i == 0 {
			firstSpace = space.Name
		}

		w.Separate()

		w.CommentFunc(func(w *writer.GoWriter) {
			w.Write(space.Name)
			if space.Description != "" {
				w.Write(" ", space.Description)
			}
			if space.Equivalent != "" {
				w.Separate()
				w.Writef("It is equivalent to [%s].", space.Equivalent)
			}
			writeChannelComments(w, space)
		})
		w.LineWriteln(space.Name)

		if len(space.Aliases) > 0 {
			aliasSpaces = append(aliasSpaces, space)
		}

		lastSpace = space.Name
	}

	w.Separate()
	w.Comment(nameLen, " is the number of [Space] values, including [", nameInvalid, "].")
	w.Comment("It is the length of an array indexed by Space.")
	w.LineWriteln(nameLen)

	w.Separate()
	w.Comment(nameFirst, " is the first valid color space.")
	w.LineWriteln(nameFirst, " = ", firstSpace)

	w.Separate()
	w.Comment(nameLast, " is the last valid color space.")
	w.LineWriteln(nameLast, " = ", lastSpace)

	w.End()

	w.Separate()
	w.BeginGroup("const ")
	for _, space := range aliasSpaces {
		for _, alias := range space.Aliases {
			w.Comment(alias, " is an alias for [", space.Name, "].")
			w.LineWrite(alias, " = ", space.Name)
		}
	}
	w.End()

	w.Separate()
	w.Method("s Space", "String")
	w.FuncResults("string")
	w.FuncBody()
	w.Switch("s")
	w.Case(nameInvalid)
	w.Return('"', nameInvalid, '"')
	for _, space := range ctx.BuiltSpaces {
		w.Case(space.Name)
		w.Return('"', space.Name, '"')
	}
	w.Default()
	w.Return(`"Space(" + strconv.FormatUint(uint64(s), 10) + ")"`)
	w.End()
	w.End()

	w.Separate()
	w.Method("s Space", "Name")
	w.FuncResults("string")
	w.FuncBody()
	w.Switch("s")
	w.Case(nameInvalid)
	w.Returnf(`"%s"`, nameInvalid)
	for _, space := range ctx.BuiltSpaces {
		w.Case(space.Name)
		w.Return('"', space.CssName, '"')
	}
	w.Default()
	w.Return(`""`)
	w.End()
	w.End()

	w.Separate()
	w.Method("s Space", "CssName")
	w.FuncResults("string")
	w.FuncBody()
	w.Switch("s")
	w.Case(nameInvalid)
	w.Return(`""`)
	for _, space := range ctx.BuiltSpaces {
		w.Case(space.Name)
		w.Return('"', space.CssName, '"')
	}
	w.Default()
	w.Return(`""`)
	w.End()
	w.End()
}

func genSpacePkgLookupFunc(ctx *Context, w *writer.GoWriter) {
	minCssName, maxCssName := math.MaxInt, 0

	w.Separate()
	w.Func("LookupName")
	w.FuncParams("name string")
	w.FuncResults("Space")
	w.FuncBody()
	w.Switch("name")
	for _, space := range ctx.BuiltSpaces {
		w.Casef(`"%s"`, space.Name)
		w.Return(space.Name)
		minCssName, maxCssName = min(minCssName, len(space.CssName)), max(maxCssName, len(space.CssName))
		for _, alias := range space.Aliases {
			w.Casef(`"%s"`, alias)
			w.Return(space.Name)
		}
		for _, alias := range space.CssAliases {
			minCssName, maxCssName = min(minCssName, len(alias)), max(maxCssName, len(alias))
		}
	}
	w.Default()
	w.Return(nameInvalid)
	w.End()
	w.End()

	w.Import("/internal/ascii")

	w.Separate()
	w.Func("LookupCssName")
	w.FuncParams("name string")
	w.FuncResults("Space")
	w.FuncBody()
	w.BeginGroup("const ")
	w.LineWrite("minLen = ", minCssName)
	w.LineWrite("maxLen = ", maxCssName)
	w.End()
	w.If("len(name) < minLen || len(name) > maxLen")
	w.Return(nameInvalid)
	w.End()
	w.LineWriteln("var buf [maxLen]byte")
	w.LineWriteln("n := copy(buf[:], name)")
	w.LineWriteln("ascii.ToLowerBytes(buf[:n])")
	w.Separate()
	w.Switch("string(buf[:n])")
	for _, space := range ctx.BuiltSpaces {
		w.Casef(`"%s"`, space.CssName)
		w.Return(space.Name)
		for _, alias := range space.CssAliases {
			w.Casef(`"%s"`, alias)
			w.Return(space.Name)
		}
	}
	w.Default()
	w.Return(nameInvalid)
	w.End()
	w.End()
}

func writeChannelComments(w *writer.GoWriter, space *model.Space) {
	w.Separate()
	for i := 0; i < len(space.Channels); {
		first := space.Channels[i]

		j := i + 1
		for j < len(space.Channels) && sameRange(first, space.Channels[j]) {
			j++
		}
		w.Write("\n\t")
		for k := i; k < j; k++ {
			if k > i {
				w.Write(", ")
			}
			w.Write(space.Channels[k].Ident)
		}

		w.Write(
			": [",
			formatFloat(first.Min, shortest),
			", ",
			formatFloat(first.Max, shortest),
		)

		if first.Circular {
			w.Write(')')
		} else {
			w.Write(']')
		}

		if first.Unrestricted {
			w.Write(" (typical)")
		}

		i = j
	}
}

func sameRange(a, b model.Channel) bool {
	return a.Min == b.Min && a.Max == b.Max && a.Circular == b.Circular && a.Unrestricted == b.Unrestricted
}
