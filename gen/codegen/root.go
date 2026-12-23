package codegen

import (
	"log"

	"colors.thma.dev/gen/codegen/writer"
)

func GenerateRootPkg(ctx *Context) {
	pkg := ctx.RootPkg
	if !pkg.IsValid() {
		log.Fatalf("codegen: colors: invalid package %+v", pkg)
	}

	w := newWriter(ctx, pkg)

	emitGoFile(ctx, w, "color", func(w *writer.GoWriter) {
		genRootPkgColor(ctx, w)
		genRootPkgColorChannel(ctx, w)
	})

	emitGoFile(ctx, w, "color_convert", func(w *writer.GoWriter) {
		genRootPkgColorConvertPublicMethods(ctx, w)
	})
	emitGoFile(ctx, w, "color_convert_hub", func(w *writer.GoWriter) {
		w.AddBuildTags("!colors_full")

		stats := genRootPkgColorConvertPrivateMethods(ctx, w, false)
		log.Printf("    unique conversions: direct=%d, hub=%d\n",
			stats.DirectCounts(),
			stats.HubCounts(),
		)
	})
	emitGoFile(ctx, w, "color_convert_full", func(w *writer.GoWriter) {
		w.AddBuildTags("colors_full")

		stats := genRootPkgColorConvertPrivateMethods(ctx, w, true)
		log.Printf("    unique conversions: direct=%d, hub=%d\n",
			stats.DirectCounts(),
			stats.HubCounts(),
		)
	})

	emitGoFile(ctx, w, "color_to", func(w *writer.GoWriter) {
		genRootPkgColorToPtr(ctx, w)
	})

	emitGoFile(ctx, w, "color_constructors", func(w *writer.GoWriter) {
		genRootPkgColorConstructors(ctx, w)
	})

	emitGoFile(ctx, w, "color_string", func(w *writer.GoWriter) {
		genRootPkgColorStringMethod(ctx, w)
	})

	emitGoFile(ctx, w, "color_gamut", func(w *writer.GoWriter) {
		genRootPkgGamut(ctx, w)
	})

	emitGoFile(ctx, w, "color_clamp", func(w *writer.GoWriter) {
		genRootPkgClamp(ctx, w)
	})

	emitGoFile(ctx, w, "mixer", func(w *writer.GoWriter) {
		genRootPkgMixerMethod(ctx, w)
	})

	emitGoFile(ctx, w, "parser", func(w *writer.GoWriter) {
		w.Import("/internal/ascii")

		genRootPkgParser(ctx, w)
	})

	emitGoFile(ctx, w, "named", func(w *writer.GoWriter) {
		w.Import("/internal/ascii")

		genRootPkgNamedColor(ctx, w)
	})
}
