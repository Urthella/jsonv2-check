// Package check is an analyzer for the differences between encoding/json and encoding/json/v2 that
// can be seen in a type.
package check

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

// The kinds of finding, which are the categories of the diagnostics.
const (
	Nil       = "nil"       // a nil slice or map: null in v1, empty in v2
	OmitEmpty = "omitempty" // v1 asks whether the Go value is empty, v2 whether the JSON is
	Duration  = "duration"  // time.Duration: nanoseconds in v1, an error in v2
	Bytes     = "bytes"     // arrays of bytes, and slices of a named byte type
	String    = "string"    // the string option on something that is not a number
	Method    = "method"    // methods that v1 skips and v2 calls
	Order     = "order"     // maps: sorted in v1, in random order in v2
	Case      = "case"      // names that v2 no longer matches when reading
	Array     = "array"     // arrays must have the exact length when reading
	Invalid   = "invalid"   // types and tags that v2 refuses
	Unknown   = "unknown"   // values that are not known here, so not checked
)

var kinds = []string{Nil, OmitEmpty, Duration, Bytes, String, Method, Order, Case, Array, Invalid, Unknown}

var skip string

// Analyzer reports what changes when the JSON calls of a package move to encoding/json/v2.
var Analyzer = &analysis.Analyzer{
	Name: "jsonv2check",
	Doc: `find types whose JSON changes, or fails, under encoding/json/v2

It looks at the types that a package gives to encoding/json, and at every struct type with a json tag.`,
	URL: "https://github.com/Urthella/jsonv2-check",
	Run: run,
}

func init() {
	Analyzer.Flags.StringVar(&skip, "skip", "", "kinds to leave out, separated by commas: "+strings.Join(kinds, ", "))
}

type checker struct {
	pass    *analysis.Pass
	tags    map[token.Pos]*ast.BasicLit // of the fields in this package
	skip    []string
	seen    map[visit]bool
	found   map[finding]bool
	unknown []token.Pos
}

type visit struct {
	typ types.Type
	ctx
}

type finding struct {
	kind, name string
	pos        token.Pos
}

// ctx is how a value is reached.
type ctx struct {
	write bool // Marshal, not Unmarshal
	addr  tri  // whether the value is addressable
}

type tri int8

const (
	maybe tri = iota
	yes
	no
)

// place is what a finding is about: a struct field, or the value given to a call.
type place struct {
	pos     token.Pos
	name    string
	fix     *analysis.SuggestedFix
	foreign bool // a field of another package, reported where the walk began, and once
	depth   int  // how deep inside this place, because a type can hold itself
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, tags: map[token.Pos]*ast.BasicLit{}, seen: map[visit]bool{}, found: map[finding]bool{}}
	for k := range strings.SplitSeq(skip, ",") {
		if k = strings.TrimSpace(k); k == "" {
			continue
		} else if !slices.Contains(kinds, k) {
			return nil, fmt.Errorf("-skip: no kind %q, only %s", k, strings.Join(kinds, ", "))
		}
		c.skip = append(c.skip, k)
	}

	in := inspector.New(pass.Files)
	for n := range in.PreorderSeq((*ast.Field)(nil)) {
		if f := n.(*ast.Field); f.Tag != nil && len(f.Names) == 1 {
			c.tags[f.Names[0].Pos()] = f.Tag
		}
	}
	// Calls first: they know whether the value is addressable and whether it is read or written.
	followed := map[*ast.Ident]bool{}
	for n := range in.PreorderSeq((*ast.CallExpr)(nil)) {
		if id, arg, write := jsonCall(pass.TypesInfo, n.(*ast.CallExpr)); arg != nil {
			followed[id] = true
			c.root(pass.TypesInfo.TypeOf(arg), place{pos: arg.Pos(), name: "the value"}, write)
		}
	}
	for n := range in.PreorderSeq((*ast.Ident)(nil)) {
		if _, _, ok := jsonFunc(pass.TypesInfo, n.(*ast.Ident)); ok && !followed[n.(*ast.Ident)] {
			c.unknown = append(c.unknown, n.Pos())
		}
	}
	for n := range in.PreorderSeq((*ast.StructType)(nil)) {
		s, _ := pass.TypesInfo.TypeOf(n.(*ast.StructType)).(*types.Struct)
		if s == nil || !hasJSONTag(s) {
			continue
		}
		var t types.Type = s
		name := "struct"
		if tn := typeName(pass, n.(*ast.StructType)); tn != nil {
			t, name = tn.Type(), tn.Name()
		}
		c.value(t, place{pos: n.Pos(), name: name}, n.Pos(), ctx{write: true}, false)
		c.value(t, place{pos: n.Pos(), name: name}, n.Pos(), ctx{write: false}, false)
	}
	c.reportUnknown()
	return nil, nil
}

// jsonCall returns the function and the value of a call of encoding/json, and whether it is written.
func jsonCall(info *types.Info, call *ast.CallExpr) (id *ast.Ident, arg ast.Expr, write bool) {
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		id = f.Sel
	case *ast.Ident:
		id = f
	default:
		return nil, nil, false
	}
	n, write, ok := jsonFunc(info, id)
	if !ok || n >= len(call.Args) { // Unmarshal(f()), where f returns both
		return nil, nil, false
	}
	return id, call.Args[n], write
}

// jsonFunc says which argument of a function of encoding/json is the value, and whether it is written.
func jsonFunc(info *types.Info, id *ast.Ident) (arg int, write, ok bool) {
	fn, _ := info.Uses[id].(*types.Func)
	if fn == nil {
		return 0, false, false
	}
	switch fn.FullName() {
	case "encoding/json.Marshal", "encoding/json.MarshalIndent", "(*encoding/json.Encoder).Encode":
		return 0, true, true
	case "encoding/json.Unmarshal":
		return 1, false, true
	case "(*encoding/json.Decoder).Decode":
		return 0, false, true
	}
	return 0, false, false
}

func (c *checker) root(t types.Type, at place, write bool) {
	if t == nil {
		return
	}
	c.value(t, at, at.pos, ctx{write: write, addr: no}, false)
}

func (c *checker) report(kind string, at place, format string, args ...any) {
	f := finding{kind, at.name, at.pos}
	if at.foreign {
		f.pos = 0
	}
	if slices.Contains(c.skip, kind) || c.found[f] {
		return
	}
	c.found[f] = true
	d := analysis.Diagnostic{Pos: at.pos, Category: kind, Message: at.name + ": " + fmt.Sprintf(format, args...) + " [" + kind + "]"}
	if at.fix != nil {
		d.SuggestedFixes = []analysis.SuggestedFix{*at.fix}
	}
	c.pass.Report(d)
}

func (c *checker) reportUnknown() {
	if len(c.unknown) == 0 {
		return
	}
	slices.Sort(c.unknown)
	c.unknown = slices.Compact(c.unknown)
	lines := []string{}
	for _, p := range c.unknown[1:min(len(c.unknown), 6)] {
		pos := c.pass.Fset.Position(p)
		lines = append(lines, fmt.Sprintf("%s:%d", pos.Filename[strings.LastIndexAny(pos.Filename, `/\`)+1:], pos.Line))
	}
	more := ""
	if len(lines) > 0 {
		more = "; also at " + strings.Join(lines, ", ")
	}
	if n := len(c.unknown) - 6; n > 0 {
		more += fmt.Sprintf(" and %d more", n)
	}
	c.report(Unknown, place{pos: c.unknown[0], name: "not checked"}, "what is encoded here is not known, because it is an interface, a type parameter or a call through a function value%s", more)
}

// value looks at one value: a field, an element, or what a call was given. root is where the walk
// began. quiet says that an empty value is left out, so a nil one makes no difference.
func (c *checker) value(t types.Type, at place, root token.Pos, x ctx, quiet bool) {
	if at.depth++; at.depth > 10 {
		return
	}

	if isNamed(t, "time", "Duration") {
		c.report(Duration, at, "time.Duration is a number of nanoseconds in v1 and an error in v2; FormatDurationAsNano(true) of encoding/json keeps the number")
		return
	}
	if isNamed(t, "encoding/json/jsontext", "Value") {
		return // raw JSON, which has methods
	}
	if own, ptr := methods(t, x.write); own {
		return // it says itself what its JSON is
	} else if ptr {
		if x.addr != yes {
			when := "is not addressable here, so v1 ignores its"
			if x.addr == maybe {
				when = "has a method that v1 ignores when the value is not addressable: its"
			}
			c.report(Method, at, "%s %s pointer-receiver marshal method; v2 always calls it", short(c.pass, t), when)
		}
		return
	}

	switch u := t.Underlying().(type) {
	case *types.Interface:
		c.unknown = append(c.unknown, at.pos)
	case *types.Pointer:
		c.value(u.Elem(), at, root, ctx{x.write, yes}, false)
	case *types.Slice:
		c.slice(u, at, root, x, quiet)
	case *types.Array:
		if types.Identical(u.Elem(), types.Typ[types.Byte]) {
			c.report(Bytes, at, "[%d]byte is an array of numbers in v1 and a base64 string in v2; FormatByteArrayAsArray(true) of encoding/json keeps the array", u.Len())
			return
		}
		if !x.write {
			c.report(Array, at, "v2 refuses a JSON array that does not have exactly %d elements; v1 fills in or drops the rest", u.Len())
		}
		c.value(u.Elem(), at, root, x, false)
	case *types.Map:
		c.mapType(u, at, root, x, quiet)
	case *types.Struct:
		if v := (visit{t, x}); !c.seen[v] {
			c.seen[v] = true
			c.structType(u, short(c.pass, t), root, x)
		}
	}
}

func (c *checker) slice(u *types.Slice, at place, root token.Pos, x ctx, quiet bool) {
	empty := "[]"
	if types.Identical(u.Elem(), types.Typ[types.Byte]) {
		empty = `""`
	} else if b, ok := u.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
		if own, ptr := methods(u.Elem(), x.write); !own && !ptr {
			c.report(Bytes, at, "a slice of %s is a base64 string in v1 and an array of numbers in v2", short(c.pass, u.Elem()))
		}
	}
	if x.write && !quiet {
		c.report(Nil, at, "a nil slice is null in v1 and %s in v2; json.FormatNilSliceAsNull(true) keeps null", empty)
	}
	c.value(u.Elem(), at, root, ctx{x.write, yes}, false)
}

func (c *checker) mapType(u *types.Map, at place, root token.Pos, x ctx, quiet bool) {
	if x.write {
		if !quiet {
			c.report(Nil, at, "a nil map is null in v1 and {} in v2; json.FormatNilMapAsNull(true) keeps null")
		}
		c.report(Order, at, "v1 sorts the keys of a map and v2 does not; json.Deterministic(true) sorts them")
	}
	if isNamed(u.Key(), "time", "Duration") {
		c.value(u.Key(), at, root, x, false)
	}
	if name := keyMethod(u.Key(), x.write); name != "" {
		c.report(Method, at, "v1 never calls %s of a map key and v2 does", name)
	}
	c.value(u.Elem(), at, root, ctx{x.write, no}, false)
}

func (c *checker) structType(s *types.Struct, name string, root token.Pos, x ctx) {
	if msg := refused(s); msg != "" {
		c.report(Invalid, place{pos: root, name: name}, "v2 refuses this type: %s", msg)
	}
	var unnamed []string
	var first place
	for i := range s.NumFields() {
		f, tag := s.Field(i), parseTag(s.Tag(i))
		if tag.ignored || !f.Exported() && !f.Embedded() {
			continue
		}
		at := place{pos: f.Pos(), name: name + "." + f.Name()}
		if f.Pkg() != c.pass.Pkg {
			at.pos, at.foreign = root, true
		}
		if f.Embedded() && tag.name == "" {
			t, inner := f.Type(), x
			if p, ok := types.Unalias(t).(*types.Pointer); ok {
				t, inner.addr = p.Elem(), yes
			}
			if e, ok := t.Underlying().(*types.Struct); ok {
				if v := (visit{t, inner}); !c.seen[v] {
					c.seen[v] = true
					c.structType(e, short(c.pass, t), root, inner)
				}
				continue
			}
		}
		if tag.name == "" && !tag.cased && !x.write && !f.Embedded() {
			if unnamed = append(unnamed, strconv.Quote(f.Name())); len(unnamed) == 1 {
				first = at
				first.name = name
			}
		}
		if tag.str && !isNumber(f.Type(), x.write) {
			c.report(String, at, "v2 refuses the string option on %s; v1 quotes strings and booleans and ignores the rest", short(c.pass, f.Type()))
		}
		omitZero := tag.omitZero && !hasIsZero(f.Type()) // for the zero value, and not for what a method says
		if tag.omitEmpty && x.write {
			at := at
			at.fix = c.fixOmitEmpty(f, tag)
			c.omitEmpty(f.Type(), at, omitZero)
		}
		c.value(f.Type(), at, root, x, tag.omitEmpty || omitZero)
	}
	if n := len(unnamed); n > 4 {
		unnamed = append(unnamed[:3], fmt.Sprintf("%d more", n-3))
	}
	if len(unnamed) > 0 {
		c.report(Case, first, "with no name in the tag, v2 reads only %s; v1 also reads any other case, such as %s", strings.Join(unnamed, ", "), strings.ToLower(unnamed[0]))
	}
}

// omitEmpty reports a field that v1 and v2 do not leave out for the same values.
func (c *checker) omitEmpty(t types.Type, at place, omitZero bool) {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return // reported as unknown
	}
	own, ptr := methods(t, true)
	custom := own || ptr
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case custom || omitZero:
		case u.Info()&types.IsNumeric != 0:
			c.report(OmitEmpty, at, "omitempty leaves out 0 in v1 but not in v2")
		case u.Info()&types.IsBoolean != 0:
			c.report(OmitEmpty, at, "omitempty leaves out false in v1 but not in v2")
		}
		if !custom || neverEmpty(t) {
			return
		}
	case *types.Interface:
		c.report(OmitEmpty, at, `omitempty leaves out only a nil interface in v1; v2 also leaves out one that holds "", [], {} or a nil`)
		return
	case *types.Pointer:
		if canBeEmpty(u.Elem(), nil) {
			c.report(OmitEmpty, at, `omitempty leaves out only a nil pointer in v1; v2 also leaves out one to a value whose JSON is null, "", [] or {}`)
		}
		return
	case *types.Struct:
		if !custom {
			if canBeEmpty(t, nil) {
				c.report(OmitEmpty, at, "omitempty does nothing on a struct in v1; v2 leaves it out when its JSON is {}")
			}
			return
		}
	default:
		if !custom && !isNamed(t, "encoding/json/jsontext", "Value") {
			return // slices, maps and arrays: the same
		}
	}
	if !neverEmpty(t) {
		c.report(OmitEmpty, at, `omitempty looks at the Go value in v1; v2 leaves %s out when its own JSON is null, "", [] or {}`, short(c.pass, t))
	}
}

// canBeEmpty says whether a value can become null, "", [] or {}.
func canBeEmpty(t types.Type, seen []types.Type) bool {
	if slices.ContainsFunc(seen, func(s types.Type) bool { return types.Identical(s, t) }) {
		return false
	}
	if own, ptr := methods(t, true); own || ptr {
		return !neverEmpty(t)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0
	case *types.Array:
		return u.Len() == 0
	case *types.Struct:
		for i := range u.NumFields() {
			f, tag := u.Field(i), parseTag(u.Tag(i))
			switch {
			case tag.ignored || !f.Exported() && !f.Embedded():
			case f.Embedded() && tag.name == "":
				if !canBeEmpty(f.Type(), append(seen, t)) {
					return false
				}
			case tag.omitZero:
			case tag.omitEmpty && canBeEmpty(f.Type(), append(seen, t)):
			default:
				return false
			}
		}
		return true
	}
	return true // a pointer, slice, map or interface
}

// refused says why v2 returns an error for a struct type, or "".
func refused(s *types.Struct) string {
	usable, tagged := false, false
	for i := range s.NumFields() {
		f, tag := s.Field(i), parseTag(s.Tag(i))
		tagged = tagged || tag.present
		if tag.ignored {
			continue
		}
		if !f.Exported() && !f.Embedded() {
			continue
		}
		usable = true
		if !f.Embedded() || tag.name != "" {
			continue
		}
		t := f.Type()
		if p, ok := types.Unalias(t).(*types.Pointer); ok {
			t = p.Elem()
		}
		if _, ok := t.Underlying().(*types.Struct); !ok {
			return fmt.Sprintf("the embedded field %s is not a struct and has no name in its tag", f.Name())
		}
		for _, write := range []bool{true, false} {
			if _, ptr := methods(t, write); ptr {
				return fmt.Sprintf("the embedded field %s has a marshal or unmarshal method and no name in its tag", f.Name())
			}
		}
		if tag.omitEmpty || tag.omitZero || tag.str {
			return fmt.Sprintf("the embedded field %s has options but no name", f.Name())
		}
	}
	if s.NumFields() > 0 && !usable && !tagged {
		return "it has no exported fields"
	}
	return tagError(s)
}

// typeName returns the name that a type declaration gives to a struct type, or nil.
func typeName(pass *analysis.Pass, s *ast.StructType) *types.TypeName {
	for id, o := range pass.TypesInfo.Defs {
		if tn, ok := o.(*types.TypeName); ok && id.End() < s.Pos() && tn.Type().Underlying() == pass.TypesInfo.TypeOf(s) {
			return tn
		}
	}
	return nil
}

func short(pass *analysis.Pass, t types.Type) string {
	return types.TypeString(t, types.RelativeTo(pass.Pkg))
}

func isNamed(t types.Type, pkg, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == name && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == pkg
}

// isNumber says whether v2 takes the string option on t.
func isNumber(t types.Type, write bool) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok && isNamed(p.Elem(), "time", "Time") || isNamed(t, "time", "Time") {
		return false // v2 writes it without calling its methods
	}
	if own, ptr := methods(t, write); own || ptr {
		return true // its methods decide
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsNumeric != 0 || isNamed(t, "encoding/json", "Number")
}

// neverEmpty knows types whose own JSON is never null, "", [] or {}.
func neverEmpty(t types.Type) bool {
	return isNamed(t, "time", "Time") || isNamed(t, "math/big", "Int")
}

// methods says whether *t has a JSON method, and whether t itself has the one that is called.
// Unmarshal always has a pointer.
func methods(t types.Type, write bool) (own, ptr bool) {
	names := []string{"UnmarshalJSONFrom", "UnmarshalJSON", "UnmarshalText"}
	if write {
		names = []string{"MarshalJSONTo", "MarshalJSON", "AppendText", "MarshalText"}
	}
	if types.IsInterface(t) {
		return false, false
	}
	for _, n := range names { // the first one wins
		if hasMethod(types.NewPointer(t), n) {
			return !write || hasMethod(t, n), true
		}
		if hasMethod(t, n) { // t is a pointer
			return true, true
		}
	}
	return false, false
}

// keyMethod returns a method of t that only v2 calls when t is the key of a map.
func keyMethod(t types.Type, write bool) string {
	if isNamed(t, "time", "Time") {
		return "" // v2 writes it without calling its methods
	}
	names := []string{"UnmarshalJSONFrom", "UnmarshalJSON"}
	if write {
		names = []string{"MarshalJSONTo", "MarshalJSON"}
	}
	b, ok := t.Underlying().(*types.Basic)
	isString := ok && b.Info()&types.IsString != 0
	for _, n := range names {
		if hasMethod(t, n) || hasMethod(types.NewPointer(t), n) {
			return n
		}
	}
	// v1 does call these, but not on strings and not through a pointer.
	for _, n := range []string{"AppendText", "MarshalText"} {
		if write && hasMethod(types.NewPointer(t), n) && (isString || !hasMethod(t, n)) {
			return n
		}
	}
	return ""
}

func hasMethod(t types.Type, name string) bool {
	sel := types.NewMethodSet(t).Lookup(nil, name)
	if sel == nil {
		return false
	}
	want := map[string]string{
		"MarshalJSON":       "func() ([]byte, error)",
		"MarshalText":       "func() ([]byte, error)",
		"AppendText":        "func([]byte) ([]byte, error)",
		"MarshalJSONTo":     "func(*encoding/json/jsontext.Encoder) error",
		"UnmarshalJSON":     "func([]byte) error",
		"UnmarshalText":     "func([]byte) error",
		"UnmarshalJSONFrom": "func(*encoding/json/jsontext.Decoder) error",
	}[name]
	sig := sel.Type().(*types.Signature)
	bare := func(t *types.Tuple) *types.Tuple {
		var vs []*types.Var
		for v := range t.Variables() {
			vs = append(vs, types.NewParam(0, nil, "", v.Type()))
		}
		return types.NewTuple(vs...)
	}
	got := types.TypeString(types.NewSignatureType(nil, nil, nil, bare(sig.Params()), bare(sig.Results()), sig.Variadic()), nil)
	return strings.ReplaceAll(got, "uint8", "byte") == want
}

func hasIsZero(t types.Type) bool {
	for _, t := range []types.Type{t, types.NewPointer(t)} {
		if types.NewMethodSet(t).Lookup(nil, "IsZero") != nil {
			return true
		}
	}
	return false
}

func hasJSONTag(s *types.Struct) bool {
	for i := range s.NumFields() {
		if parseTag(s.Tag(i)).present {
			return true
		}
	}
	return false
}
