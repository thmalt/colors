package codegen

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/thmalt/colors/gen/codegen/model"
	"github.com/thmalt/colors/gen/codegen/writer"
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

func genRootPkgColorConvertMethods(ctx *Context, w *writer.GoWriter, directConversion bool) conversionStats {
	stats := newConversionStats()
	for _, space := range ctx.BuiltSpaces {
		genRootPkgColorConvertMethod(ctx, w, space, stats, directConversion)
	}
	return stats
}

func genRootPkgColorConvertMethod(ctx *Context, w *writer.GoWriter, dst *model.Space, stats conversionStats, directConversion bool) {
	names := dst.ChannelIdent()
	hasNamedReturn := slices.Contains(names, "c")

	lowerFnName := toLowerCaseFirstWord(dst.Name)
	dstIdent := ctx.SpacePkg.Join(dst.Name)

	var retList string
	if !hasNamedReturn {
		retList = joinIdentsWithType(FloatType, names...)
	} else {
		retList = joinRepeatN(FloatType, len(names))
	}

	w.Separate()
	w.Comment(dst.Name, " returns the color components in the [", dstIdent, "] color space.")
	w.Method("c Color", dst.Name)
	w.FuncResults(retList)
	w.FuncBody()
	if eq := ctx.SpaceByName(dst.Equivalent); eq != nil {
		w.Return("c.", toLowerCaseFirstWord(eq.Name), "()")
	} else {
		w.Return("c.", lowerFnName, "()")
	}
	w.End()

	for _, alias := range dst.Aliases {
		w.Separate()
		w.Comment(alias, " is an alias for [Color.", dst.Name, "].")
		w.Method("c Color", alias)
		w.FuncResults(retList)
		w.FuncBody()
		if eq := ctx.SpaceByName(dst.Equivalent); eq != nil {
			w.Return("c.", toLowerCaseFirstWord(eq.Name), "()")
		} else {
			w.Return("c.", lowerFnName, "()")
		}
		w.End()
	}

	w.Separate()
	w.Comment(lowerFnName, " returns the color components in the [", dstIdent, "] color space.")
	w.Method("c *Color", lowerFnName)
	w.FuncResults(retList)
	w.FuncBody()

	if eq := ctx.SpaceByName(dst.Equivalent); eq != nil {
		w.Return("c.", toLowerCaseFirstWord(eq.Name), "()")
		w.End()
		return
	}

	var args = make([]string, len(names))
	for i := range args {
		args[i] = "c.c" + strconv.FormatInt(int64(i+1), 10)
	}

	sub := w.SubWriter()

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

		cases = append(cases[:0], ctx.SpacePkg.Join(src.Name))
		for _, name := range src.Equivalents {
			cases = append(cases, ctx.SpacePkg.Join(name))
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

			sub.WriteCallln(ctx.ConvertPkg.Join(fnName), args...)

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

			sub.Write(ctx.ConvertPkg.Join(hubToDstFn), '(')
			sub.WriteCall(ctx.ConvertPkg.Join(srcToHubFn), args...)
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

	if foundPath {
		w.Drain(sub)
	} else {
		if !hasNamedReturn {
			w.Return()
		} else {
			w.Return(joinRepeatN("0", len(names)))
		}
	}

	w.End()
}
