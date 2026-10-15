package codegen

import (
	"fmt"
	"math"
	"reflect"
	"runtime/debug"
	"strings"
)

const (
	// for RawMixer, Color.Channel[N]
	MinGeneratedChannelCount = 4

	FloatType = "float64"

	DefaultPrecision = 6
	AlphaPrecision   = DefaultPrecision

	DebugPrecision = 8

	AppendFloatFuncName  = "appendFloat"
	snapToAnchorFuncName = "snapToAnchor"

	PanicUnreachable = `panic("unreachable")`

	defaultHubD50 = "XyzD50"
	defaultHubD65 = "XyzD65"
)

func uintBits(bits int) int {
	switch {
	case bits <= 8:
		return 8
	case bits <= 16:
		return 16
	case bits <= 32:
		return 32
	default:
		return 64
	}
}

func uintBitsForValue(n int) int {
	switch {
	case n <= math.MaxUint8:
		return 8
	case n <= math.MaxUint16:
		return 16
	case n <= math.MaxUint32:
		return 32
	default:
		return 64
	}
}

func buildChannelCounts(ctx *Context) []bool {
	counts := make([]bool, ctx.MaxChannelCount+1)
	for _, space := range ctx.BuiltSpaces {
		counts[space.ChannelCount()] = true
	}
	counts[ctx.MaxChannelCount] = true
	return counts
}

func ModuleAndPathByType(a any) (module string, path string) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", ""
	}

	t := reflect.TypeOf(a)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	pkgPath := t.PkgPath()
	for _, m := range info.Deps {
		if strings.HasPrefix(pkgPath, m.Path) {
			fmt.Println()
			module = m.Path
		}
	}

	path = "." + strings.TrimPrefix(pkgPath, module)

	return module, path
}

func genFloat(x float64) string {
	s := formatFloat(snapToAnchor(x), shortest)
	if strings.IndexByte(s, '.') >= 0 {
		return s
	}
	return s + ".0"
}
