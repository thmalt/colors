package codegen

import (
	"log"

	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

func GenerateConvertPkg(ctx *Context) {
	pkg := ctx.ConvertPkg
	if !pkg.IsValid() {
		log.Fatalf("codegen: convert: invalid package %+v", pkg)
	}

	w := newWriter(ctx, pkg)

	genConvertPkgConversionFiles(ctx, w)

	if ctx.Opts.LUT {
		log.Println("    Generating sRGB LUT")

		emitGoFile(ctx, w, "srgb_lut_static", func(w *writer.GoWriter) {
			w.AddBuildTags("static || st || colors_full")

			w.Separate()
			w.LineWriteln("type nopOnce struct{}")
			w.Separate()
			w.LineWriteln("func (nopOnce) Do(func()) {}")

			genConvertPkgPrecomputedLUT(w, 8)
			genConvertPkgPrecomputedLUT(w, 16)
		})

		emitGoFile(ctx, w, "srgb_lut_runtime", func(w *writer.GoWriter) {
			w.AddBuildTags("!static && !st && !colors_full")
			w.Import("sync")

			genConvertPkgRuntimeLUT(w, 8)
			genConvertPkgRuntimeLUT(w, 16)
		})
	}

	emitGoFile(ctx, w, "whitepoint", func(w *writer.GoWriter) {
		genConvertPkgWhitePoint(ctx, w)
	})
}

func genConvertPkgConversionFiles(ctx *Context, w *writer.GoWriter) {
	ctx.TotalConversionGenerated = 0

	type spaceAlias struct {
		Alias string
		Space *model.Space
	}

	var spaceAliases []spaceAlias

	for i, space := range ctx.BuiltSpaces {
		if space == nil {
			log.Printf("space at index %d is nil\n", i)
			continue
		}

		if len(space.Aliases) > 0 {
			for _, alias := range space.Aliases {
				spaceAliases = append(spaceAliases, spaceAlias{
					Alias: alias,
					Space: space,
				})
			}
		}

		filename := space.Name
		if space.SnakeName != "" {
			filename = space.SnakeName
		}

		emitGoFile(ctx, w, snakeCase(filename), func(w *writer.GoWriter) {
			ctx.TotalConversionGenerated += genConvertPkgSpaceConversions(ctx, w, space)
		})
	}

	aliasCount := 0
	emitGoFile(ctx, w, "aliases", func(w *writer.GoWriter) {
		// alias <-> alias
		for i, spaceAlias := range spaceAliases {
			paramsVars := spaceAlias.Space.ChannelIdent()

			alias := spaceAlias.Alias
			name := spaceAlias.Space.Name

			for _, other := range spaceAliases[i+1:] {
				if name == other.Space.Name {
					continue
				}

				resultsVars := other.Space.ChannelIdent()

				aliasCount += genConvertPkgAliasFunc(
					ctx, w,
					Pair{alias, other.Alias},
					Pair{spaceAlias.Space.Name, other.Space.Name},
					paramsVars, resultsVars,
				)
				aliasCount += genConvertPkgAliasFunc(
					ctx, w,
					Pair{other.Alias, alias},
					Pair{other.Space.Name, spaceAlias.Space.Name},
					resultsVars, paramsVars,
				)
			}
		}

		// alias <-> canonical
		for _, spaceAlias := range spaceAliases {
			paramsVars := spaceAlias.Space.ChannelIdent()

			alias := spaceAlias.Alias
			name := spaceAlias.Space.Name

			for _, space := range ctx.BuiltSpaces {
				if name == space.Name {
					continue
				}

				resultsVars := space.ChannelIdent()

				aliasCount += genConvertPkgAliasFunc(
					ctx, w,
					Pair{alias, space.Name},
					Pair{name, space.Name},
					paramsVars, resultsVars,
				)
				aliasCount += genConvertPkgAliasFunc(
					ctx, w,
					Pair{space.Name, alias},
					Pair{space.Name, name},
					resultsVars, paramsVars,
				)
			}
		}
	})

	ctx.TotalConversionGenerated += aliasCount
}
