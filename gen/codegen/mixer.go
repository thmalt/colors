package codegen

import (
	"log"

	"colors.thma.dev/gen/codegen/writer"
)

func GenerateMixerPkg(ctx *Context) {
	pkg := ctx.MixerPkg
	if !pkg.IsValid() {
		log.Fatalf("codegen: mixer: invalid package %+v", pkg)
	}

	w := newWriter(ctx, pkg)

	emitGoFile(ctx, w, "raw", func(w *writer.GoWriter) {
		w.Import(ctx.InterpPkg.Path)

		genMixerPkgRawMixer(ctx, w)
	})
}
