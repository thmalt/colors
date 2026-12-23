package codegen

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"colors.thma.dev/gen/codegen/data"
	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

func genRootPkgParser(ctx *Context, w *writer.GoWriter) {
	w.Separate()
	w.Method("p *parser", "parseColorSpace")
	w.FuncParams("originColor Color")
	w.FuncResults("Color, error")
	w.FuncBody()
	w.LineWriteln("var buf [", ctx.MaxCssNameLength+1, "]byte")
	w.LineWriteln("n := copy(buf[:], p.t.Text())")
	w.LineWriteln("ascii.ToLowerBytes(buf[:n])")

	w.Separate()
	w.LineWriteln("start, end := p.t.TokenStart(), p.t.TokenEnd()")
	w.LineWriteln("p.next()")

	w.Separate()
	w.Switch("string(buf[:n])")

	sub := w.SubWriter()
	for _, s := range ctx.BuiltSpaces {
		if s.UseGenericColorFunction {
			sub.Reset()
			sub.Write('"', strings.ToLower(s.CssName), '"')
			for _, alias := range s.CssAliases {
				sub.Write(", ", '"', strings.ToLower(alias), '"')
			}
			w.Case(sub.Bytes())

			switch s.ParseKind {
			case model.Parse01:
				w.Return("p.parseColorSpace01(originColor, ", w.Qual(ctx.SpacePkg, s.Name), ", ", w.Qual(ctx.SpacePkg, chIdentSetType+s.ChannelIdentFlagsName()), ")")

			case model.ParseLabLike:
				scale := s.Channels[1].Max
				if ps := s.Channels[1].PercentScale; ps != 0 {
					scale = ps
				}
				w.Return("p.parseLabLike(originColor, ", w.Qual(ctx.SpacePkg, s.Name), ", ", s.Channels[0].Max, ", ", scale, ")")

			case model.ParseLchLike:
				scale := s.Channels[1].Max
				if ps := s.Channels[1].PercentScale; ps != 0 {
					scale = ps
				}
				w.Return("p.parseLchLike(originColor, ", w.Qual(ctx.SpacePkg, s.Name), ", ", s.Channels[0].Max, ", ", scale, ")")
			default:
				log.Printf("gen: RootPkg: unknown ParseKind: %v\n", s.ParseKind)
			}
		}
	}
	w.Default()
	w.LineWriteln("p.setErr(errInvalidColor)")
	w.LineWriteln(`p.setErrMsg("unknown color space")`)
	w.LineWriteln("p.setErrTextAt(start, end)")
	w.Return("Color{}, p.fail()")
	w.End()
	w.End()
}

type group struct {
	name       string
	names      []string
	r, g, b, a uint8
}

func groupNamedColor(namedColors []data.NamedColor) (minLen, maxLen int, groups []*group) {
	byColor := make(map[[4]uint8]*group)
	minLen, maxLen = math.MaxInt, 0
	for _, nc := range namedColors {
		name := nc.Lower()
		minLen, maxLen = min(minLen, len(name)), max(maxLen, len(name))

		key := [4]uint8{nc.R, nc.G, nc.B, nc.A}
		g := byColor[key]
		if g == nil {
			g = &group{name: nc.Name, r: nc.R, g: nc.G, b: nc.B, a: nc.A}
			byColor[key] = g
			groups = append(groups, g)
		}
		g.names = append(g.names, strconv.Quote(name))
	}
	return
}

func genRootPkgNamedColor(ctx *Context, w *writer.GoWriter) {
	minLen, maxLen, groups := groupNamedColor(ctx.NamedColors)

	w.Separate()
	w.BeginGroup("const ")
	w.LineWriteln("minNamedColorLength = ", minLen)
	w.LineWriteln("maxNamedColorLength = ", maxLen)
	w.End()

	w.Separate()
	w.Func("lookupNamedColor")
	w.FuncParams("name string")
	w.FuncResults("Color, bool")
	w.FuncBody()

	w.LineWriteln("const maxU8F ", FloatType, "= 255")

	w.Separate()
	w.If("len(name) < minNamedColorLength || len(name) > maxNamedColorLength")
	w.Return("Color{}, false")
	w.End()

	w.Separate()
	w.LineWriteln("var buf [maxNamedColorLength]byte")
	w.LineWriteln("n := copy(buf[:], name)")
	w.LineWriteln("ascii.ToLowerBytes(buf[:n])")
	w.Separate()
	w.Switch("string(buf[:n])")
	for _, g := range groups {
		w.Case(strings.Join(g.names, ", "))
		w.Begin("return Color")
		w.LineWrite("space: ", w.Qual(ctx.SpacePkg, "Srgb"), ',')
		w.LineWritef("c1: %s,", fmtU8F(g.r))
		w.LineWritef("c2: %s,", fmtU8F(g.g))
		w.LineWritef("c3: %s,", fmtU8F(g.b))
		w.LineWritef("alpha: %s,", fmtU8F(g.a))
		w.End(", true")
	}
	w.Default()
	w.Return("Color{}, false")
	w.End()
	w.End()
}

func fmtU8F(v uint8) string {
	switch v {
	case 0:
		return "0"
	case math.MaxUint8:
		return "1"
	default:
		return fmt.Sprintf("%d / maxU8F", v)
	}
}
