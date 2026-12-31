package check

import (
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// jsonOptions finds the value of the json key in a tag in backquotes. A tag in quotes is left alone.
var jsonOptions = regexp.MustCompile("[` ]json:\"([^\"]*)\"")

// fixOmitEmpty rewrites the tag so that v1 writes the same JSON as before, and v2 the same as v1.
func (c *checker) fixOmitEmpty(f *types.Var, tag jsonTag) *analysis.SuggestedFix {
	lit := c.tags[f.Pos()]
	with, ok := insteadOfOmitEmpty(f.Type(), tag.omitZero)
	if lit == nil || !ok || f.Origin() != f { // in a generic type, another instance may need another option
		return nil
	}
	m := jsonOptions.FindStringSubmatchIndex(lit.Value)
	if m == nil {
		return nil
	}
	options := lit.Value[m[2]:m[3]]
	fixed := strings.Replace(options, ",omitempty", with, 1)
	if fixed == options {
		return nil
	}
	msg := "Use omitzero instead of omitempty"
	if with == "" {
		msg = "Remove omitempty"
	}
	return &analysis.SuggestedFix{Message: msg, TextEdits: []analysis.TextEdit{{
		Pos: lit.Pos(), End: lit.End(), NewText: []byte(lit.Value[:m[2]] + fixed + lit.Value[m[3]:]),
	}}}
}

// insteadOfOmitEmpty returns the option, with its comma, that leaves out in both versions what
// omitempty leaves out in v1. ok is false when there is none.
func insteadOfOmitEmpty(t types.Type, omitZero bool) (option string, ok bool) {
	of := t
	if p, ok := t.Underlying().(*types.Pointer); ok {
		of = p.Elem()
	}
	if _, ok := types.Unalias(of).(*types.TypeParam); ok {
		return "", false
	}
	own, ptr := methods(t, true)
	switch u := t.Underlying().(type) {
	case *types.Struct:
		return "", true // omitempty never left out a struct
	case *types.Array:
		return "", u.Len() > 0 // nor an array with elements
	case *types.Basic:
		if own || ptr || u.Info()&(types.IsNumeric|types.IsBoolean) == 0 {
			return "", false
		}
	case *types.Pointer, *types.Interface:
	default:
		return "", false
	}
	if hasIsZero(t) {
		return "", false // omitzero asks this method, and it may call more than 0 or nil zero
	}
	if omitZero {
		return "", true
	}
	return ",omitzero", true
}
