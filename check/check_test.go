package check

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"go/types"
	"math/rand/v2"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Urthella/jsonv2-check/check/testdata/src/cases"
)

func TestReports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "calls")
}

// TestFix compares with fix.go.golden. What is not a number, a boolean, a pointer, an interface or a
// struct is left alone, and so is a type that says itself what zero is.
func TestFix(t *testing.T) {
	analysistest.RunWithSuggestedFixes(noComments{t}, analysistest.TestData(), Analyzer, "fix")
}

// TestFixKeepsV1 checks that the new tag changes nothing for the code that still uses v1.
func TestFixKeepsV1(t *testing.T) {
	pass, basic := pool(t)
	rnd := rand.New(rand.NewPCG(3, 4))
	fixed := 0
	for range 20_000 {
		typ := randomType(rnd, pass.Pkg, basic, 0)
		omitZero := rnd.IntN(4) == 0
		tag := "json:\"a,omitempty\""
		if omitZero {
			tag = "json:\"a,omitzero,omitempty\""
		}
		with, ok := insteadOfOmitEmpty(typ.types, omitZero)
		if !ok {
			continue
		}
		fixed++
		of := func(tag string) reflect.Type {
			return reflect.StructOf([]reflect.StructField{{Name: "A", Type: typ.reflect, Tag: reflect.StructTag(tag)}})
		}
		for range 5 {
			v := reflect.New(of(tag)).Elem()
			fill(rnd, v)
			b1, err1 := jsonv1.Marshal(v.Interface())
			b2, err2 := jsonv1.Marshal(v.Convert(of(strings.Replace(tag, ",omitempty", with, 1))).Interface())
			if (err1 == nil) != (err2 == nil) || !bytes.Equal(b1, b2) {
				t.Fatalf("%v with %q instead of omitempty: %s %v is now %s %v", typ.reflect, with, b1, err1, b2, err2)
			}
		}
	}
	if fixed < 1000 {
		t.Errorf("only %d types with a fix", fixed)
	}
}

// keeps is, for each kind, what the messages and the README say brings the v1 behavior back.
var keeps = map[string]json.Options{
	Nil:       json.JoinOptions(json.FormatNilSliceAsNull(true), json.FormatNilMapAsNull(true)),
	OmitEmpty: jsonv1.OmitEmptyWithLegacySemantics(true),
	Duration:  jsonv1.FormatDurationAsNano(true),
	// An array of bytes that is an array again also has a length again.
	Bytes:  json.JoinOptions(jsonv1.UnmarshalArrayFromAnyLength(true), jsonv1.FormatByteArrayAsArray(true), jsonv1.FormatBytesWithLegacySemantics(true)),
	String: json.JoinOptions(jsonv1.StringifyWithLegacySemantics(true), jsonv1.ReportErrorsWithLegacySemantics(true)),
	// Without its method, a struct with the string option is refused again.
	Method:  json.JoinOptions(jsonv1.CallMethodsWithLegacySemantics(true), jsonv1.ReportErrorsWithLegacySemantics(true)),
	Order:   json.Deterministic(true),
	Case:    json.JoinOptions(json.MatchCaseInsensitiveNames(true), jsonv1.MatchCaseSensitiveDelimiter(true)),
	Array:   jsonv1.UnmarshalArrayFromAnyLength(true),
	Invalid: jsonv1.ReportErrorsWithLegacySemantics(true),
}

// TestAgainstGo asks Go's own v1 and v2 about every type in cases: they must differ exactly for the
// types that the analyzer reports, and be the same again with the options of the reported kinds.
func TestAgainstGo(t *testing.T) {
	reported := map[string][]string{}
	for _, r := range analysistest.Run(discard{t}, analysistest.TestData(), Analyzer, "cases") {
		for _, d := range r.Diagnostics {
			name, _, _ := strings.Cut(d.Message, ":")
			name, _, _ = strings.Cut(name, ".")
			reported[name] = append(reported[name], d.Category)
		}
	}
	for name, c := range cases.All {
		kinds := reported[name]
		delete(reported, name)
		all := []json.Options{jsontext.PreserveRawStrings(true)}
		for _, k := range kinds {
			if keeps[k] == nil {
				t.Errorf("%s: no options for %s", name, k)
			}
			all = append(all, keeps[k])
		}
		if diff := differs(t, c); (diff != "") != (len(kinds) > 0) {
			t.Errorf("%s: reported %v, but Go says: %q", name, kinds, diff)
		}
		if diff := differs(t, c, all...); diff != "" {
			t.Errorf("%s: still different with the options for %v: %s", name, kinds, diff)
		}
		// Every reported kind is needed: without its options there is a difference.
		for _, k := range kinds {
			rest := []json.Options{}
			for _, o := range kinds {
				if o != k {
					rest = append(rest, keeps[o])
				}
			}
			if differs(t, c, rest...) == "" {
				t.Errorf("%s: %s is reported but makes no difference", name, k)
			}
		}
	}
	delete(reported, "not checked")
	if len(reported) > 0 {
		t.Errorf("reported, but not in cases.All: %v", reported)
	}
}

func differs(t *testing.T, c cases.Case, opts ...json.Options) string {
	t.Helper()
	for _, v := range c.Write {
		for range 5 { // the order of a map is random
			b1, err1 := jsonv1.Marshal(v)
			b2, err2 := json.Marshal(v, opts...)
			if (err1 == nil) != (err2 == nil) || err1 == nil && !bytes.Equal(b1, b2) {
				return fmt.Sprintf("write %+v: v1 %s %v, v2 %s %v", v, b1, err1, b2, err2)
			}
		}
	}
	for _, in := range c.Read {
		p1, p2 := reflect.New(reflect.TypeOf(c.Write[0])), reflect.New(reflect.TypeOf(c.Write[0]))
		err1 := jsonv1.Unmarshal([]byte(in), p1.Interface())
		err2 := json.Unmarshal([]byte(in), p2.Interface(), opts...)
		if (err1 == nil) != (err2 == nil) || err1 == nil && !reflect.DeepEqual(p1.Interface(), p2.Interface()) {
			return fmt.Sprintf("read %s: v1 %+v %v, v2 %+v %v", in, p1.Elem(), err1, p2.Elem(), err2)
		}
	}
	return ""
}

// TestRandomTypes builds struct types twice, once for reflect and once for the analyzer, and
// asks Go again: where the analyzer says nothing, v1 and v2 must agree on every value.
func TestRandomTypes(t *testing.T) {
	pass, basic := pool(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	quiet, loud := 0, 0
	for range 20_000 {
		typ := randomStruct(rnd, pass.Pkg, basic, 0)
		ask := func(write bool) (kinds []string, keep []json.Options) {
			p := *pass
			p.Report = func(d analysis.Diagnostic) {
				kinds, keep = append(kinds, d.Category), append(keep, keeps[d.Category])
			}
			c := &checker{pass: &p, seen: map[visit]bool{}, found: map[finding]bool{}}
			c.value(typ.types, place{pos: 1, name: "x"}, 1, ctx{write: write, addr: no}, false)
			return kinds, keep
		}
		kinds, keep := ask(true)
		readKinds, readKeep := ask(false)
		if len(kinds) == 0 || len(readKinds) == 0 {
			quiet++
		} else {
			loud++
		}
		for range 5 {
			v := reflect.New(typ.reflect).Elem()
			fill(rnd, v)
			b1, err1 := jsonv1.Marshal(v.Interface())
			b2, err2 := json.Marshal(v.Interface(), keep...)
			if (err1 == nil) != (err2 == nil) || err1 == nil && !bytes.Equal(b1, b2) {
				t.Fatalf("%v\nreported %v\nv1 %s %v\nv2 %s %v", typ.reflect, kinds, b1, err1, b2, err2)
			}
			if err1 != nil {
				continue
			}
			// Read it back, sometimes with small letters in the names and shorter arrays.
			if rnd.IntN(2) == 0 {
				b1 = []byte(strings.NewReplacer(`"A":`, `"a":`, `,0]`, `]`, `[0]`, `[]`).Replace(string(b1)))
			}
			p1, p2 := reflect.New(typ.reflect), reflect.New(typ.reflect)
			err1 = jsonv1.Unmarshal(b1, p1.Interface())
			err2 = json.Unmarshal(b1, p2.Interface(), readKeep...)
			if (err1 == nil) != (err2 == nil) || err1 == nil && !reflect.DeepEqual(p1.Interface(), p2.Interface()) {
				t.Fatalf("%v\nreported %v\nread %s\nv1 %+v %v\nv2 %+v %v", typ.reflect, readKinds, b1, p1.Elem(), err1, p2.Elem(), err2)
			}
		}
	}
	if quiet < 1000 || loud < 1000 {
		t.Errorf("%d types without a finding and %d with one: too few to mean anything", quiet, loud)
	}
}

func pool(t *testing.T) (*analysis.Pass, []pair) {
	var pass *analysis.Pass
	for _, r := range analysistest.Run(discard{t}, analysistest.TestData(), Analyzer, "cases") {
		pass = r.Pass
	}
	basic := []pair{
		{types.Typ[types.Int], reflect.TypeFor[int]()}, {types.Typ[types.Bool], reflect.TypeFor[bool]()},
		{types.Typ[types.String], reflect.TypeFor[string]()}, {types.Typ[types.Byte], reflect.TypeFor[byte]()},
		{types.Typ[types.Float64], reflect.TypeFor[float64]()},
	}
	for _, v := range cases.Pool {
		basic = append(basic, pair{goType(t, pass.Pkg, reflect.TypeOf(v)), reflect.TypeOf(v)})
	}
	return pass, basic
}

type pair struct {
	types   types.Type
	reflect reflect.Type
}

func goType(t *testing.T, pkg *types.Package, r reflect.Type) types.Type {
	if o := pkg.Scope().Lookup(r.Name()); o != nil && strings.HasSuffix(r.PkgPath(), "/cases") {
		return o.Type()
	}
	for _, imp := range pkg.Imports() {
		for name := range strings.FieldsSeq(r.Name() + " RawMessage") { // RawMessage is an alias
			if o := imp.Scope().Lookup(name); o != nil && (imp.Path() == r.PkgPath() || name == "RawMessage" && r.Name() == "Value") {
				return o.Type()
			}
		}
	}
	t.Fatalf("no go/types type for %v", r)
	return nil
}

func randomType(rnd *rand.Rand, pkg *types.Package, basic []pair, depth int) pair {
	if depth > 2 {
		return basic[rnd.IntN(len(basic))]
	}
	switch rnd.IntN(10) {
	case 0:
		e := randomType(rnd, pkg, basic, depth+1)
		return pair{types.NewSlice(e.types), reflect.SliceOf(e.reflect)}
	case 1:
		e := randomType(rnd, pkg, basic, depth+1)
		return pair{types.NewPointer(e.types), reflect.PointerTo(e.reflect)}
	case 2:
		e := randomType(rnd, pkg, basic, depth+1)
		n := rnd.IntN(3)
		return pair{types.NewArray(e.types, int64(n)), reflect.ArrayOf(n, e.reflect)}
	case 3:
		for {
			k, e := basic[rnd.IntN(len(basic))], randomType(rnd, pkg, basic, depth+1)
			if !k.reflect.Comparable() || k.reflect.Kind() == reflect.Struct || k.reflect.Kind() == reflect.Array {
				continue
			}
			return pair{types.NewMap(k.types, e.types), reflect.MapOf(k.reflect, e.reflect)}
		}
	case 4:
		return randomStruct(rnd, pkg, basic, depth+1)
	}
	return basic[rnd.IntN(len(basic))]
}

func randomStruct(rnd *rand.Rand, pkg *types.Package, basic []pair, depth int) pair {
	var vars []*types.Var
	var tags []string
	var fields []reflect.StructField
	for i := range 1 + rnd.IntN(2) {
		name := string(rune('A' + i))
		e := randomType(rnd, pkg, basic, depth)
		tag := []string{"", `json:"f` + name + `"`, `json:",omitempty"`, `json:",omitempty"`, `json:",omitzero"`, `json:",string"`, `json:",omitzero,omitempty"`}[rnd.IntN(7)]
		vars = append(vars, types.NewField(1, pkg, name, e.types, false))
		tags = append(tags, tag)
		fields = append(fields, reflect.StructField{Name: name, Type: e.reflect, Tag: reflect.StructTag(tag)})
	}
	return pair{types.NewStruct(vars, tags), reflect.StructOf(fields)}
}

// fill sets v to something small: often zero or empty, because that is where v1 and v2 part.
func fill(rnd *rand.Rand, v reflect.Value) {
	if rnd.IntN(3) == 0 || v.Type() == reflect.TypeFor[time.Time]() || v.Type() == reflect.TypeFor[netip.Addr]() {
		return
	}
	switch v.Type() {
	case reflect.TypeFor[jsontext.Value]():
		v.SetBytes([]byte([]string{"{}", "1", "null", `""`}[rnd.IntN(4)]))
		return
	case reflect.TypeFor[jsonv1.Number]():
		v.SetString([]string{"0", "1"}[rnd.IntN(2)])
		return
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int64:
		v.SetInt(int64(rnd.IntN(3)))
	case reflect.Uint8:
		v.SetUint(uint64(rnd.IntN(3)))
	case reflect.Float64:
		v.SetFloat(float64(rnd.IntN(3)) / 2)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.String:
		v.SetString(string(rune('a' + rnd.IntN(3))))
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(rnd, v.Elem())
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), rnd.IntN(3), 3))
		for i := range v.Len() {
			fill(rnd, v.Index(i))
		}
	case reflect.Array:
		for i := range v.Len() {
			fill(rnd, v.Index(i))
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		if rnd.IntN(2) == 0 {
			k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			fill(rnd, k)
			fill(rnd, e)
			v.SetMapIndex(k, e)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				fill(rnd, v.Field(i))
			}
		}
	}
}

func TestSkip(t *testing.T) {
	defer func() { skip = "" }()
	skip = "nil, order"
	r := analysistest.Run(discard{t}, analysistest.TestData(), Analyzer, "calls")
	got := []string{}
	for _, d := range r[0].Diagnostics {
		got = append(got, d.Category)
	}
	slices.Sort(got)
	if want := []string{Case, Duration, Invalid, Method, Method, OmitEmpty, OmitEmpty, Unknown}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// noComments ignores only the reports that fix.go has no comments for.
type noComments struct{ t *testing.T }

func (n noComments) Errorf(format string, args ...any) {
	if !strings.Contains(format, "unexpected diagnostic") && !strings.Contains(fmt.Sprintf(format, args...), "unexpected diagnostic") {
		n.t.Errorf(format, args...)
	}
}

// discard ignores what analysistest says about comments, for the tests that do not use them.
type discard struct{ t *testing.T }

func (discard) Errorf(string, ...any) {}
