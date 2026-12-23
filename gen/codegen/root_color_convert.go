package codegen

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

type conversionStats struct {
	directFuncs map[string]struct{}
	hubFuncs    map[string]struct{}
}

func newConversionStats() conversionStats {
	return conversionStats{
		directFuncs: make(map[string]struct{}),
		hubFuncs:    make(map[string]struct{}),
	}
}

func (s *conversionStats) DirectCounts() int { return len(s.directFuncs) }
func (s *conversionStats) HubCounts() int    { return len(s.hubFuncs) }

func colorConvertPrivatePtrMethodName(name string) string {
	return toLowerCaseFirstWord(name) + "Ptr"
}

func colorConvertPrivateValueMethodName(name string) string {
	return toLowerCaseFirstWord(name) + "Value"
}

func genRootPkgColorConvertPublicMethods(ctx *Context, w *writer.GoWriter) {
	for _, space := range ctx.BuiltSpaces {
		privateName := colorConvertPrivateValueMethodName(space.Name)

		var retList string
		if names := space.ChannelIdent(); !slices.Contains(names, "c") {
			retList = joinIdentsWithType(FloatType, names...)
		} else {
			retList = joinRepeatN(FloatType, len(names))
		}

		w.Separate()
		w.Comment(space.Name, " returns the color components in the [", ctx.SpacePkg.Qual(space.Name), "] color space.")
		w.Method("c Color", space.Name)
		w.FuncResults(retList)
		w.FuncBody()
		if eq := ctx.SpaceByName(space.Equivalent); eq != nil {
			w.Return("c.", colorConvertPrivateValueMethodName(eq.Name), "()")
		} else {
			w.Return("c.", privateName, "()")
		}
		w.End()

		for _, alias := range space.Aliases {
			w.Separate()
			w.Comment(alias, " is an alias for [Color.", space.Name, "].")
			w.Method("c Color", alias)
			w.FuncResults(retList)
			w.FuncBody()
			if eq := ctx.SpaceByName(space.Equivalent); eq != nil {
				w.Return("c.", colorConvertPrivateValueMethodName(eq.Name), "()")
			} else {
				w.Return("c.", privateName, "()")
			}
			w.End()
		}
	}
}

func genRootPkgColorConvertPrivateMethods(ctx *Context, w *writer.GoWriter, directConversion bool) conversionStats {
	stats := newConversionStats()
	for _, space := range ctx.BuiltSpaces {
		genRootPkgColorConvertPrivateMethod(ctx, w, space, stats, directConversion)
	}
	return stats
}

func genRootPkgColorConvertPrivateMethod(ctx *Context, w *writer.GoWriter, dst *model.Space, stats conversionStats, directConversion bool) {
	names := dst.ChannelIdent()
	hasNamedReturn := slices.Contains(names, "c")

	var retList string
	if !hasNamedReturn {
		retList = joinIdentsWithType(FloatType, names...)
	} else {
		retList = joinRepeatN(FloatType, len(names))
	}

	var args = make([]string, len(names))
	for i := range args {
		args[i] = "c.c" + strconv.FormatInt(int64(i+1), 10)
	}

	sub := w.SubWriter()
	sub.In()
	sub.Switch("c.space")

	var cases []string

	var foundPath = false

	hubD50 := ctx.SpaceByName(defaultHubD50)
	hubD65 := ctx.SpaceByName(defaultHubD65)

	if hubD50 == nil {
		hubD50 = hubD65
	}
	if hubD65 == nil {
		hubD65 = hubD50
	}
	if hubD50 == nil || hubD65 == nil {
		log.Fatalln("hub not found")
	}

	for _, src := range ctx.BuiltSpaces {
		eq := ctx.SpaceByName(src.Equivalent)
		if eq != nil {
			continue
		}

		cases = append(cases[:0], w.Qual(ctx.SpacePkg, src.Name))
		for _, name := range src.Equivalents {
			cases = append(cases, w.Qual(ctx.SpacePkg, name))
		}

		if dst == src {
			sub.Case(strings.Join(cases, ", "))
			sub.ReturnInline()
			sub.WriteJoin(args, ", ")
			continue
		}

		path := ctx.Graph.FindPath(src, dst)
		if len(path) == 0 {
			log.Printf("no conversion path found: %q -> %q\n", src.Name, dst.Name)
			continue
		}
		foundPath = true
		sub.Case(strings.Join(cases, ", "))

		sub.ReturnInline()

		hub := hubD50.Name
		if src.WhitePoint == hubD65.WhitePoint {
			hub = hubD65.Name
		}

		srcOrDstIsHub := src.Name == hubD50.Name || src.Name == hubD65.Name || dst.Name == hubD50.Name || dst.Name == hubD65.Name

		// direct conversion
		if directConversion || src.Family == dst.Family || srcOrDstIsHub {
			pair := Pair{src.Name, dst.Name}
			fnName := pair.FuncName()
			if fn := ctx.ConvertFuncByPair(pair); fn != nil {
				fnName = fn.Pair.FuncName()
			}

			sub.WriteCallln(w.Qual(ctx.ConvertPkg, fnName), args...)

			stats.directFuncs[fnName] = struct{}{}
		} else {
			srcToHub := Pair{src.Name, hub}
			hubToDst := Pair{hub, dst.Name}
			srcToHubFn := srcToHub.FuncName()
			hubToDstFn := hubToDst.FuncName()

			if fn := ctx.ConvertFuncByPair(srcToHub); fn != nil {
				srcToHubFn = fn.Pair.FuncName()
			}

			if fn := ctx.ConvertFuncByPair(hubToDst); fn != nil {
				hubToDstFn = fn.Pair.FuncName()
			}

			sub.Write(w.Qual(ctx.ConvertPkg, hubToDstFn), '(')
			sub.WriteCall(w.Qual(ctx.ConvertPkg, srcToHubFn), args...)
			sub.Writeln(')')

			stats.hubFuncs[srcToHubFn] = struct{}{}
			stats.hubFuncs[hubToDstFn] = struct{}{}
		}
	}

	sub.Default()
	if !hasNamedReturn {
		sub.Return()
	} else {
		sub.Return(joinRepeatN("0", len(names)))
	}
	sub.End()

	w.Separate()
	w.Method("c *Color", colorConvertPrivatePtrMethodName(dst.Name))
	w.FuncResults(retList)
	w.FuncBody()
	if eq := ctx.SpaceByName(dst.Equivalent); eq != nil {
		w.Return("c.", colorConvertPrivatePtrMethodName(eq.Name), "()")
	} else {
		if foundPath {
			w.Write(sub.Bytes())
		} else {
			if !hasNamedReturn {
				w.Return()
			} else {
				w.Return(joinRepeatN("0", len(names)))
			}
		}
	}
	w.End()

	w.Separate()
	w.Method("c Color", colorConvertPrivateValueMethodName(dst.Name))
	w.FuncResults(retList)
	w.FuncBody()
	if eq := ctx.SpaceByName(dst.Equivalent); eq != nil {
		w.Return("c.", colorConvertPrivateValueMethodName(eq.Name), "()")
	} else {
		if foundPath {
			w.Write(sub.Bytes())
		} else {
			if !hasNamedReturn {
				w.Return()
			} else {
				w.Return(joinRepeatN("0", len(names)))
			}
		}
	}
	w.End()
}
