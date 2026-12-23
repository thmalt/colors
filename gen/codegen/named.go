package codegen

import (
	_ "embed"
	"log"
	"math"
	"strconv"
	"strings"

	"colors.thma.dev/gen/codegen/data"
	"colors.thma.dev/gen/codegen/writer"
)

func GenerateNamedPkg(ctx *Context) {
	pkg := ctx.NamedPkg
	if !pkg.IsValid() {
		log.Fatalf("codegen: named: invalid package %+v", pkg)
	}

	w := newWriter(ctx, pkg)

	emitGoFile(ctx, w, "vars", func(w *writer.GoWriter) {
		genNamedPkgVar(ctx, w)
	})

	emitGoFile(ctx, w, "all", func(w *writer.GoWriter) {
		genNamedPkgFnAll(ctx, w)
	})

	emitGoFile(ctx, w, "lookup", func(w *writer.GoWriter) {
		w.Import("/internal/ascii")

		genNamedPkgLookup(ctx, w)
	})
}

func genNamedPkgVar(ctx *Context, w *writer.GoWriter) {
	var (
		temp []byte
		rgb  string
		fn   string
	)

	w.BeginGroup("var ")
	for i, nc := range ctx.NamedColors {
		temp = temp[:0]
		temp = strconv.AppendUint(temp, uint64(nc.R), 10)
		temp = append(temp, ',', ' ')
		temp = strconv.AppendUint(temp, uint64(nc.G), 10)
		temp = append(temp, ',', ' ')
		temp = strconv.AppendUint(temp, uint64(nc.B), 10)

		opaque := nc.A == math.MaxUint8
		if opaque {
			fn, rgb = "Rgb", "rgb"
		} else {
			fn, rgb = "Rgba", "rgba"
			temp = append(temp, ',', ' ')
			temp = appendFloat(temp, float64(nc.A)/math.MaxUint8, shortest)
		}

		if i > 0 {
			w.Separate()
		}

		w.Comment(nc.Name, " is the CSS named color ", '"', nc.Lower(), '"')
		w.Comment('\t', rgb, '(', temp, ')')
		w.LineWriteln(nc.Name, " = ", w.Qual(ctx.RootPkg, fn), '(', temp, ')')
	}

	w.End()
}

func genNamedPkgFnAll(ctx *Context, w *writer.GoWriter) {
	w.Separate()
	w.Begin("type NamedColor struct ")
	w.LineWrite("Name  string")
	w.LineWrite("Color ", w.Qual(ctx.RootPkg, "Color"))
	w.End()

	w.Separate()
	w.Comment(
		"All returns all named colors sorted by name.",
		"\n\n",
		"Each call returns a new slice, so the caller may modify it freely.",
	)
	w.Func("All")
	w.FuncResults("[]NamedColor")
	w.FuncBody()
	w.Begin("return []NamedColor")
	for _, nc := range ctx.NamedColors {
		w.LineWritef("{%q, %s},", nc.Lower(), nc.Name)
	}
	w.End()
	w.End()
}

func genNamedPkgLookup(ctx *Context, w *writer.GoWriter) {
	ct := w.Qual(ctx.RootPkg, "Color")
	minLen, maxLen, groups := groupNamedColor(ctx.NamedColors)

	w.Separate()
	w.BeginGroup("const ")
	w.LineWriteln("minNamedColorLength = ", minLen)
	w.LineWriteln("maxNamedColorLength = ", maxLen)
	w.End()

	w.Separate()
	w.Comment(
		"Lookup returns the named color with the given name and reports whether it was found.",
		"\n\n",
		"The name is matched case-insensitively.",
	)
	w.Func("Lookup")
	w.FuncParams("name string")
	w.FuncResults(ct, ", bool")
	w.FuncBody()

	w.If("len(name) < minNamedColorLength || len(name) > maxNamedColorLength")
	w.Return(ct, "{}, false")
	w.End()

	w.Separate()
	w.LineWriteln("var buf [maxNamedColorLength]byte")
	w.LineWriteln("n := copy(buf[:], name)")
	w.LineWriteln("ascii.ToLowerBytes(buf[:n])")
	w.Separate()
	w.Switch("string(buf[:n])")
	for _, g := range groups {
		w.Case(strings.Join(g.colorNames, ", "))
		w.Return(g.name, ", true")
	}
	w.Default()
	w.Return(ct, "{}, false")
	w.End()
	w.End()
}

type namedColorGroup struct {
	name       string
	colorNames []string
	r, g, b, a uint8
}

func groupNamedColor(namedColors []data.NamedColor) (minLen, maxLen int, groups []*namedColorGroup) {
	byColor := make(map[[4]uint8]*namedColorGroup)
	minLen, maxLen = math.MaxInt, 0
	for _, nc := range namedColors {
		lowerName := nc.Lower()
		minLen, maxLen = min(minLen, len(lowerName)), max(maxLen, len(lowerName))
		key := [4]uint8{nc.R, nc.G, nc.B, nc.A}
		g := byColor[key]
		if g == nil {
			g = &namedColorGroup{name: nc.Name, r: nc.R, g: nc.G, b: nc.B, a: nc.A}
			byColor[key] = g
			groups = append(groups, g)
		}
		g.colorNames = append(g.colorNames, strconv.Quote(lowerName))
	}
	return
}
