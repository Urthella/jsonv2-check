package check

import (
	"encoding/json/v2"
	"errors"
	"go/types"
	"reflect"
	"strconv"
	"strings"
)

type jsonTag struct {
	name                             string
	present, ignored                 bool
	omitEmpty, omitZero, str, embeds bool
	cased                            bool // says itself how the name is matched
}

func parseTag(tag string) (t jsonTag) {
	s, ok := reflect.StructTag(tag).Lookup("json")
	t.present = ok
	if s == "-" {
		t.ignored = true
		return t
	}
	name, opts, _ := strings.Cut(s, ",")
	t.name = name
	for o := range strings.SplitSeq(opts, ",") {
		t.omitEmpty = t.omitEmpty || o == "omitempty"
		t.omitZero = t.omitZero || o == "omitzero"
		t.str = t.str || o == "string"
		t.embeds = t.embeds || o == "embed"
		t.cased = t.cased || strings.HasPrefix(o, "case:")
	}
	return t
}

// tagError asks v2 itself what it says about the tags: it makes a struct type with the same names
// and tags, where every field is an int, and marshals it.
func tagError(s *types.Struct) string {
	var fields []reflect.StructField
	for i := range s.NumFields() {
		f, tag := s.Field(i), s.Tag(i)
		t := parseTag(tag)
		if t.embeds || f.Embedded() && t.name == "" {
			continue
		}
		name := f.Name()
		if f.Embedded() {
			name = "Embedded" + strconv.Itoa(i) // v2 takes a struct type with a small letter here
		}
		sf := reflect.StructField{Name: name, Type: reflect.TypeFor[int](), Tag: reflect.StructTag(tag)}
		if !f.Exported() && !f.Embedded() {
			sf.PkgPath = "p"
		}
		fields = append(fields, sf)
	}
	if len(fields) == 0 {
		return ""
	}
	_, err := json.Marshal(reflect.New(reflect.StructOf(fields)).Interface())
	if e, ok := errors.AsType[*json.SemanticError](err); ok && e.Err != nil {
		if strings.Contains(e.Err.Error(), "no exported fields") || strings.Contains(e.Err.Error(), "unsupported `format`") {
			return "" // refused looks at embedded fields too; v1 refuses format as well
		}
		return strings.TrimPrefix(e.Err.Error(), "Go struct ")
	}
	return ""
}
