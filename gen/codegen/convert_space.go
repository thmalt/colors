package codegen

import (
	"log"
	"math"
	"strings"

	"colors.thma.dev/gen/codegen/model"
	"colors.thma.dev/gen/codegen/writer"
)

func genConvertPkgSpaceConversions(ctx *Context, w *writer.GoWriter, space *model.Space) int {
	count := 0
	params := space.ChannelIdent()
	for i, to := range ctx.BuiltSpaces {
		if to == nil {
			log.Printf("space at index %d is nil\n", i)
			continue
		}

		if space == to {
			continue
		}

		if to.Disable {
			continue
		}

		// canonical -> canonical
		if genConvertPkgSpacePair(ctx, w, space, to) {
			count++
		}

		results := to.ChannelIdent()
		for _, dstAlias := range to.Aliases {
			alias, target, implTarget := convertPkgAliasTargets("", dstAlias, space, to)
			// canonical -> alias
			count += genConvertPkgAliasFunc(
				ctx, w,
				space,
				alias, target, implTarget,
				params, results,
			)
		}

	}

	for _, srcAlias := range space.Aliases {
		for _, to := range ctx.BuiltSpaces {
			if space == to {
				continue
			}
			results := to.ChannelIdent()
			alias, target, implTarget := convertPkgAliasTargets(srcAlias, "", space, to)
			// alias -> canonical
			count += genConvertPkgAliasFunc(
				ctx, w,
				space,
				alias, target, implTarget,
				params, results,
			)

			for _, dstAlias := range to.Aliases {
				alias, target, implTarget := convertPkgAliasTargets(srcAlias, dstAlias, space, to)
				// alias -> alias
				count += genConvertPkgAliasFunc(
					ctx, w,
					space,
					alias, target, implTarget,
					params, results,
				)
			}
		}
	}

	return count
}

func convertPkgAliasTargets(srcAlias, dstAlias string, src, dst *model.Space) (alias, target, implTarget Pair) {
	if srcAlias == "" {
		srcAlias = src.Name
	}
	if dstAlias == "" {
		dstAlias = dst.Name
	}

	alias = Pair{srcAlias, dstAlias}
	target = Pair{src.Name, dst.Name}
	implTarget = target

	if src.Equivalent != "" {
		implTarget.From = src.Equivalent
	}
	if dst.Equivalent != "" {
		implTarget.To = dst.Equivalent
	}

	return
}

func genConvertPkgAliasFunc(ctx *Context, w *writer.GoWriter, space *model.Space, alias, target, implTarget Pair, params, result []string) int {
	if _, ok := ctx.impls[alias]; ok {
		return 0
	}

	ctx.impls[alias] = struct{}{}

	aliasFn := alias.FuncName()
	targetFn := target.FuncName()

	w.Separate()
	w.CommentFunc(func(w *writer.GoWriter) {
		w.Writef("%s is an alias for [%s].\n", aliasFn, targetFn)
		writeChannelComments(w, space)
	})
	w.Func(aliasFn)
	w.FuncParams(joinIdentsWithType(FloatType, params...))
	if ContainsAny(params, result) {
		w.FuncResults(joinRepeatN(FloatType, len(result)))
	} else {
		w.FuncResults(joinIdentsWithType(FloatType, result...))
	}
	w.FuncBody()
	w.ReturnInline()
	if !implTarget.IsNone() {
		w.WriteCallln(implTarget.FuncName(), params...)
	} else {
		w.WriteCallln(targetFn, params...)
	}
	w.End()

	return 1
}

func buildConversion(ctx *Context, from, to *model.Space) (Path, []GenOp) {
	path := ctx.Graph.FindPath(from, to)
	ops := buildGenOps(ctx, path, true)
	ops = combineOps(ops)

	if len(ops) == 0 {
		return path, ops
	}

	eqFrom := ctx.SpaceByName(from.Equivalent)
	eqTo := ctx.SpaceByName(to.Equivalent)

	if from.Equivalent != "" && eqFrom == nil {
		log.Fatalln("Equivalent space", from.Equivalent, "is unavailable")
	}
	if to.Equivalent != "" && eqTo == nil {
		log.Fatalln("Equivalent space", to.Equivalent, "is unavailable")
	}

	if eqFrom != nil || eqTo != nil {
		if eqFrom == to || eqTo == from {
			path = Path{{
				From: from,
				To:   to,
			}}
			ops = nil
		} else if ops[0].Type != OpTransfer {
			f := from
			t := to

			if eqFrom != nil {
				f = eqFrom
			}
			if eqTo != nil {
				t = eqTo
			}

			ops = []GenOp{{
				Op: Op{
					Type: OpCall,
					Pair: Pair{from.Name, to.Name},
					Func: Pair{f.Name, t.Name},
				},
			}}
		}
	}

	eqFilter := make([]GenOp, 0, len(ops))
	for i := 0; i < len(ops); i++ {
		if ops[i].Type == OpCall {
			pair := ops[i].Pair

			f := ctx.SpaceByName(pair.From)
			t := ctx.SpaceByName(pair.To)
			if t != nil && f != nil {
				eqFrom := ctx.SpaceByName(t.Equivalent)
				eqTo := ctx.SpaceByName(f.Equivalent)
				if f == eqFrom || t == eqTo {
					continue
				}
			}
		}

		eqFilter = append(eqFilter, ops[i])
	}
	ops = eqFilter

	return path, ops
}

func genConvertPkgSpacePair(ctx *Context, w *writer.GoWriter, from, to *model.Space) bool {
	pair := Pair{from.Name, to.Name}
	if _, ok := ctx.impls[pair]; ok {
		return false
	}

	path, ops := buildConversion(ctx, from, to)

	if len(path) == 0 {
		log.Printf("Not found conversion path: %q -> %q\n", from.Name, to.Name)
		return false
	}

	ctx.impls[pair] = struct{}{}

	if !ctx.Opts.EmbedMatrix {
		ops = replaceMatrixWithCall(ops)
	}

	paramsVars := from.ChannelIdent()
	resultsVars := to.ChannelIdent()

	var scope VariableScope
	scope.ReserveAll(paramsVars...)

	var retString string

	// variable hasReturnVars of params and results
	hasReturnVars := scope.ContainsAny(resultsVars...)
	if hasReturnVars {
		retString = joinRepeatN(FloatType, len(resultsVars))
	} else {
		scope.ReserveAll(resultsVars...)
		retString = joinIdentsWithType(FloatType, resultsVars...)
	}

	funcName := FuncName(from.Name, to.Name)

	commentPath := make([]*Node, 0, len(path))
	for _, next := range path {
		if n := len(commentPath); n > 0 && next.To.Equivalent == commentPath[n-1].To.Name {
			commentPath = commentPath[:n-1]
		}
		commentPath = append(commentPath, next)
	}

	w.Separate()
	w.CommentFunc(func(w *writer.GoWriter) {
		eqFrom, eqTo := ctx.ResolveSpacePairName(from.Equivalent, to.Equivalent)
		if eqFrom != nil || eqTo != nil {
			f := from
			t := to

			if eqFrom != nil {
				f = eqFrom
			}
			if eqTo != nil {
				t = eqTo
			}

			if f != t && (len(ops) > 0 && ops[0].Type != OpTransfer) {
				w.Writef("Equivalent to [%s]\n", FuncName(f.Name, t.Name))
				w.Writeln()
			}
		}
		w.Writef("Conversion path (%d steps):\n", len(commentPath))
		w.Separate()
		w.Writeln("\t", from.DisplayName)
		for _, node := range commentPath {
			w.Writeln("\t-> ", node.To.DisplayName)
		}
		writeChannelComments(w, from)
	})
	w.Func(funcName)
	w.FuncParams(joinIdentsWithType(FloatType, paramsVars...))
	w.FuncResults(retString)
	w.FuncBody()

	sub := w.SubWriter()
	inputVars := paramsVars

	returned := false

	last := len(ops) - 1

	separate := false

	for idx, op := range ops {
		isLastOp := idx == last

		switch op.Type {
		case OpCall:
			if separate {
				sub.Separate()
			}
			separate = false

			fn := op.Func.FuncName()

			if isLastOp {
				sub.ReturnInline()
				sub.WriteCallln(fn, inputVars...)
				returned = true
			} else {
				var outputVars []string
				outputVars = op.OutputVars
				if len(outputVars) == 0 {
					outputVars = scope.CreateIndexedUniqueN("f", len(inputVars))
				}

				sub.LineWriteJoin(outputVars, ", ")
				if scope.ContainsAll(outputVars...) {
					sub.Write(" = ")
				} else {
					sub.Write(" := ")
				}
				sub.WriteCallln(fn, inputVars...)

				scope.ReserveAll(outputVars...)
				inputVars = outputVars
			}
		case OpTransfer:
			if separate {
				sub.Separate()
			}
			separate = false

			if isLastOp {
				sub.ReturnInline()
				for i := range inputVars {
					if i > 0 {
						sub.Write(", ")
					}
					sub.Write(op.Transfer, '(', inputVars[i], ')')
				}
				returned = true
			} else {
				outputVars := op.OutputVars
				sub.LineWriteJoin(outputVars, ", ")
				if scope.ContainsAll(outputVars...) {
					sub.Write(" = ")
				} else {
					sub.Write(" := ")
				}
				for i := range inputVars {
					if i > 0 {
						sub.Write(", ")
					}
					sub.Write(op.Transfer, '(', inputVars[i], ')')
				}
				inputVars = outputVars
			}
		case OpCbrt:
			if idx > 0 {
				sub.Separate()
			}
			separate = true

			w.Import("math")

			for _, v := range inputVars {
				sub.LineWriteln(v, " = math.Cbrt(", v, ")")
			}
		case OpCube:
			if idx > 0 {
				sub.Separate()
			}
			separate = true

			for _, v := range inputVars {
				sub.LineWriteln(v, " *= ", v, " * ", v)
			}

		case OpMatrix:
			if idx > 0 {
				sub.Separate()
			}
			separate = true

			outputVars := op.OutputVars

			needTemp := len(outputVars) == 0 || ContainsAny(inputVars, outputVars)
			if needTemp {
				outputVars = scope.CreateIndexedUniqueN("f", len(inputVars))
			}

			if isLastOp {
				if !needTemp && scope.ContainsAll(resultsVars...) {
					outputVars = resultsVars
				} else {
					resultsVars = outputVars
					hasReturnVars = true
				}
			}

			l := len(inputVars)
			for i, out := range outputVars {
				startLen := sub.Len()

				sub.LineWrite(out)

				if scope.Reserve(out) {
					sub.Write(" := ")
				} else {
					sub.Write(" = ")
				}

				varName := ""
				count := 0

				for j, v := range inputVars {
					f := snapToAnchor(op.Matrix[i*l+j])
					if f == 0 {
						continue
					}
					count++
					neg := math.Signbit(f)
					if neg {
						f = -f
						if count == 1 {
							sub.Write('-')
						} else {
							sub.Write(" - ")
						}
					} else if count > 1 {
						sub.Write(" + ")
					}

					if f == 1 {
						sub.Write(v)
						if count == 1 && !neg {
							varName = v
						} else {
							varName = ""
						}
					} else {
						sub.Write(formatFloat(f, shortest), '*', v)
						varName = ""
					}
				}
				sub.Newline()

				if varName != "" && (!isLastOp && ops[idx+1].Type == OpCall || isLastOp && hasReturnVars) {
					sub.Truncate(startLen)
					outputVars[i] = inputVars[i]
				}
			}
			inputVars = outputVars
		}
	}

	w.Drain(sub)

	if !returned {
		if last > 0 {
			w.Separate()
		}

		if hasReturnVars {
			w.Return(strings.Join(inputVars, ", "))
		} else {
			w.Return()
		}
	}

	w.End()

	return true
}
