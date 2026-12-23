//go:build ignore

package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"colors.thma.dev/gen/codegen"
	"colors.thma.dev/gen/codegen/writer"
)

func logOption(name string, enabled bool) {
	state := "disabled"
	if enabled {
		state = "enabled"
	}

	log.Printf("    %-14s %s", name+":", state)
}

func main() {
	log.SetFlags(0)

	var (
		enableDebug = os.Getenv("DEBUG") != ""

		all    = os.Getenv("ALL") != ""
		lut    = os.Getenv("LUT") != ""
		force  = os.Getenv("FW") != ""
		format = os.Getenv("NOFMT") == ""
		embed  = os.Getenv("NOEMBED") == ""
	)

	ctx := codegen.NewContext(codegen.Options{
		FormatSource: format,
		EmbedMatrix:  embed,
		LUT:          all || lut,
		ForceWrite:   force,
	})

	ctx.SetModuleByType(ctx)
	ctx.Directory = findRoot("./")

	ctx.ConvertPkg = writer.NewPkg("convert", "/convert")
	ctx.RootPkg = writer.NewPkg("colors", "/")
	ctx.SpacePkg = writer.NewPkg("space", "/space")
	ctx.InterpPkg = writer.NewPkg("interp", "/interp")
	ctx.MixerPkg = writer.NewPkg("mixer", "/mixer")
	ctx.NamedPkg = writer.NewPkg("named", "/named")

	ctx.AddSpace(codegen.Spaces[:]...)
	ctx.AddConvertFunc(codegen.ConvertFuncs[:]...)
	ctx.AddWhitePoint(codegen.WhitePoints[:]...)

	beg := time.Now()

	log.Println("Build options:")
	logOption("LUT", ctx.Opts.LUT)
	logOption("Embed matrix", ctx.Opts.EmbedMatrix)
	logOption("Format source", ctx.Opts.FormatSource)
	logOption("Force write", ctx.Opts.ForceWrite)

	log.Println()
	log.Println("Building...")
	ctx.Build()

	log.Println()

	if enableDebug {
		log.Println("Spaces order:")
		for i, space := range ctx.BuiltSpaces {
			log.Printf("%d\t%s\n", i, space.Name)
		}
		logGraphPaths(ctx)
	}

	log.Println("Generating convert package...")
	codegen.GenerateConvertPkg(ctx)

	log.Println("Generating space package...")
	codegen.GenerateSpacePkg(ctx)

	log.Println("Generating colors package...")
	codegen.GenerateRootPkg(ctx)

	log.Println("Generating mixer package...")
	codegen.GenerateMixerPkg(ctx)

	log.Println("Generating named package...")
	codegen.GenerateNamedPkg(ctx)

	log.Println("Generating internal packages...")
	codegen.GenerateInternalPkgs(ctx)

	end := time.Now()

	log.Println()
	log.Printf("INFO: Spaces: %d, Conversion: %d\n", len(ctx.BuiltSpaces), ctx.TotalConversionGenerated)

	log.Println()
	log.Printf("Completed in %v.\n", end.Sub(beg))
}

func logGraphPaths(ctx *codegen.Context) {
	log.Println()
	log.Println("Conversion path counts:")
	for i, s := range ctx.BuiltSpaces {
		for j := i + 1; j < len(ctx.BuiltSpaces); j++ {
			to := ctx.BuiltSpaces[j]

			allPath := ctx.Graph.FindAllPath(s, to)
			log.Println(len(allPath), s.Name, "->", to.Name)
			printPaths(allPath)
			allPath = ctx.Graph.FindAllPath(to, s)
			log.Println(len(allPath), to.Name, "->", s.Name)
			printPaths(allPath)

			log.Println()
		}
	}
	log.Println()
}

func printPaths(allPath []codegen.Path) {
	var sb strings.Builder
	for _, path := range allPath {
		if len(path) == 0 {
			continue
		}
		sb.Reset()
		sb.WriteString(path[0].From.Name)
		for _, node := range path {
			sb.WriteString(" -> ")
			sb.WriteString(node.To.Name)
		}
		log.Printf("\t%s", sb.String())
	}
}

func findRoot(dir string) string {
	if _, err := os.Stat("go.mod"); err == nil {
		return dir
	}

	var (
		prev string
		path string = dir
	)

	if !filepath.IsAbs(path) {
		if p, err := filepath.Abs(path); err == nil {
			path = p
		}
	}

	for {
		path = filepath.Dir(path)
		if prev == path {
			break
		}

		if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
			return path
		}
		prev = path
	}

	return dir
}
