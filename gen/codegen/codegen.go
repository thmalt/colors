package codegen

import (
	"log"
	"path/filepath"
	"strings"

	"colors.thma.dev/gen/codegen/writer"
)

func emitGoFile(ctx *Context, w *writer.GoWriter, filename string, emit func(w *writer.GoWriter)) {
	w.Reset()

	w.SetBuildTags(ctx.Opts.BuildTags)

	emit(w)

	rel := filepath.Join(w.Pkg().Path, normalizeGenFilename(filename))
	written := w.SaveGoFile(filepath.Join(ctx.Directory, rel), ctx.Opts.ForceWrite)
	if written {
		log.Printf("· Generate file .%s", filepath.ToSlash(rel))
	}
}

func normalizeGenFilename(filename string) string {
	const suffix = "_gen.go"

	if strings.HasSuffix(filename, suffix) {
		return filename
	}

	filename = strings.TrimSuffix(filename, ".go")
	filename = strings.TrimSuffix(filename, "_gen")

	return filename + suffix
}
