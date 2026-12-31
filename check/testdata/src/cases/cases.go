// Package cases has one struct type per question. All has values and JSON for them, so that a test
// can ask encoding/json and encoding/json/v2 what they do.
package cases

import (
	"encoding/json"
	"math/big"
	"net/netip"
	"time"
)

type (
	Letter   byte
	Level    int
	Text     string
	List     []int
	Hash     [4]byte
	Pair     struct{ A, B int }
	Optional struct { // struct types with a tag are looked at too
		A int    `json:"a,omitzero"`
		B string `json:"b,omitempty"`
	}
	hidden struct {
		C string `json:"c"`
	}
)

// Loud has its methods on the value, Quiet on the pointer.
type Loud struct{ n int }

func (Loud) MarshalJSON() ([]byte, error)  { return []byte(`"loud"`), nil }
func (*Loud) UnmarshalJSON(b []byte) error { return nil }

type Quiet struct{ N int }

func (*Quiet) MarshalJSON() ([]byte, error) { return []byte(`"quiet"`), nil }
func (*Quiet) UnmarshalJSON(b []byte) error { return nil }

type QuietText struct{ N int }

func (*QuietText) MarshalText() ([]byte, error) { return []byte("quiet"), nil }

type Key string

func (Key) MarshalJSON() ([]byte, error)  { return []byte(`"KEY"`), nil }
func (*Key) UnmarshalJSON(b []byte) error { return nil }

type TextKey string

func (TextKey) MarshalText() ([]byte, error) { return []byte("TEXT"), nil }

func (k *TextKey) UnmarshalText(b []byte) error { *k = "read"; return nil }

type Nothing struct{ on bool }

func (n Nothing) MarshalJSON() ([]byte, error) { return []byte(`null`), nil }

// Nil slices and maps.
type NilSlice struct {
	F []int `json:"f"`
}
type NilSliceEmpty struct {
	F []int `json:"f,omitempty"`
}
type NilSliceZero struct {
	F []int `json:"f,omitzero"`
}
type NilBytes struct {
	F []byte `json:"f"`
}
type NilNamed struct {
	F List `json:"f"`
}
type NilInner struct {
	F [][]int `json:"f,omitempty"`
}
type NilPointer struct {
	F *[]int `json:"f"`
}
type NilMap struct {
	F map[string]int `json:"f"`
}
type MapInner struct {
	F []map[string]int `json:"f,omitempty"`
}

// Maps.
type MapOrder struct {
	F map[string]int `json:"f,omitempty"`
}
type MapKey struct {
	F map[Key]int `json:"f,omitempty"`
}
type MapTextKey struct {
	F map[TextKey]int `json:"f,omitempty"`
}

// omitempty.
type EmptyInt struct {
	F int `json:"f,omitempty"`
}
type EmptyFloat struct {
	F float64 `json:"f,omitempty"`
}
type EmptyBool struct {
	F bool `json:"f,omitempty"`
}
type EmptyLevel struct {
	F Level `json:"f,omitempty"`
}
type EmptyQuoted struct {
	F int `json:"f,omitempty,string"`
}
type EmptyString struct {
	F string `json:"f,omitempty"`
}
type EmptyText struct {
	F Text `json:"f,omitempty"`
}
type EmptyNumber struct {
	F json.Number `json:"f,omitempty"`
}
type EmptyIntPointer struct {
	F *int `json:"f,omitempty"`
}
type EmptyStringPointer struct {
	F *string `json:"f,omitempty"`
}
type EmptyPairPointer struct {
	F *Pair `json:"f,omitempty"`
}
type EmptyOptionalPointer struct {
	F *Optional `json:"f,omitempty"`
}
type EmptyPair struct {
	F Pair `json:"f,omitempty"`
}
type EmptyOptional struct {
	F Optional `json:"f,omitempty"`
}
type EmptyAny struct {
	F any `json:"f,omitempty"`
}
type EmptyTime struct {
	F time.Time `json:"f,omitempty"`
}
type EmptyTimePointer struct {
	F *time.Time `json:"f,omitempty"`
}
type EmptyBig struct {
	F *big.Int `json:"f,omitempty"`
}
type EmptyAddr struct {
	F netip.Addr `json:"f,omitempty"`
}
type EmptyNothing struct {
	F Nothing `json:"f,omitempty"`
}
type EmptyRaw struct {
	F json.RawMessage `json:"f,omitempty"`
}
type EmptyZero struct {
	F int `json:"f,omitzero,omitempty"`
}
type EmptyArray struct {
	F [2]int `json:"f,omitempty"`
}

// time.Duration.
type Wait struct {
	F time.Duration `json:"f"`
}
type WaitSlice struct {
	F []time.Duration `json:"f,omitempty"`
}

// Bytes.
type ByteArray struct {
	F [4]byte `json:"f"`
}
type ByteArrayNamed struct {
	F Hash `json:"f"`
}
type Letters struct {
	F []Letter `json:"f,omitempty"`
}
type LetterArray struct {
	F [4]Letter `json:"f"`
}

// The string option.
type QuotedInt struct {
	F int `json:"f,string"`
}
type QuotedIntPointer struct {
	F *int `json:"f,string"`
}
type QuotedString struct {
	F string `json:"f,string"`
}
type QuotedBool struct {
	F bool `json:"f,string"`
}
type QuotedSlice struct {
	F []int `json:"f,omitempty,string"`
}
type QuotedStruct struct {
	F Pair `json:"f,string"`
}

// Methods.
type HasLoud struct {
	F Loud `json:"f"`
}
type HasQuiet struct {
	F Quiet `json:"f"`
}
type HasQuietText struct {
	F QuietText `json:"f"`
}
type HasQuietPointer struct {
	F *Quiet `json:"f"`
}
type HasQuietSlice struct {
	F []Quiet `json:"f,omitempty"`
}
type HasQuietMap struct {
	F map[string]Quiet `json:"f,omitempty"`
}

// Reading.
type NoNameTagged struct {
	Error string `json:",omitempty"`
}
type QuietArray struct {
	F *[1]Quiet `json:"f"`
}
type ZeroBytes struct {
	F [0]byte `json:"f"`
}
type EmptyArrayPointer struct {
	F *[2]int `json:"f,omitempty"`
}
type TagEmbeddedZero struct {
	hidden `json:",omitzero"`
}
type ReadArray struct {
	F [2]int `json:"f"`
}

// What v2 refuses.
type TagTypo struct {
	F string `json:"f,omitEmpty"`
}
type TagUnexported struct {
	G int
	f int `json:"f"`
}
type TagTwice struct {
	F int `json:"f"`
	G int `json:"f"`
}
type TagFormat struct {
	F time.Time `json:"f,format:RFC3339"`
}
type TagFormatText struct {
	F string `json:"f,format:x"`
}
type TagInline struct {
	hidden `json:",inline"`
}
type TagEmbedded struct {
	hidden `json:",omitempty"`
}
type EmbedsText struct {
	Text
	G int `json:"g"`
}
type TagIgnored struct {
	F func() `json:"-"`
}

// Embedded structs.
type OnlyReads struct {
	By string `json:"by"`
}

func (*OnlyReads) UnmarshalJSON(b []byte) error { return nil }

type EmbedsOnlyReads struct {
	OnlyReads
	G int `json:"g"`
}
type OnlyWrites struct {
	By string `json:"by"`
}

func (OnlyWrites) MarshalJSON() ([]byte, error) { return []byte("1"), nil }

type EmbedsOnlyWrites struct {
	OnlyWrites
	G int `json:"g"`
}
type NamedTypo struct {
	Optional `json:"o,omitEmpty"`
}
type NamedTwice struct {
	F        int `json:"o"`
	Optional `json:"o"`
}
type Named struct {
	Optional `json:"o"`
}
type NamedHidden struct {
	hidden `json:"o"`
}
type Blank struct {
	_ struct{} `json:"x"`
	A int      `json:"a"`
}
type HoldsPointer struct{ *Pair }
type EmptyHoldsPointer struct {
	F HoldsPointer `json:"f,omitempty"`
}

// Methods that only a pointer has.
type QuietKey int

func (*QuietKey) MarshalText() ([]byte, error) { return []byte("k"), nil }

type MapQuietKey struct {
	F map[QuietKey]int `json:"f,omitempty"`
}
type MapBig struct {
	F map[*big.Int]int `json:"f,omitempty"`
}
type MapTime struct {
	F map[time.Time]int `json:"f,omitempty"`
}
type Mixed struct{ N int }

func (Mixed) MarshalText() ([]byte, error)  { return []byte("text"), nil }
func (*Mixed) MarshalJSON() ([]byte, error) { return []byte(`"json"`), nil }

type HasMixed struct {
	F Mixed `json:"f"`
}

// Uint says uint8 where the documentation says byte.
type Uint struct {
	F []int `json:"f"`
}

func (Uint) MarshalJSON() ([]uint8, error) { return []uint8("1"), nil }

// IsZero that disagrees.
type Never []int

func (Never) IsZero() bool { return false }

type NeverInt int

func (NeverInt) IsZero() bool { return false }

type NeverZero struct {
	F Never `json:"f,omitzero"`
}
type NeverZeroInt struct {
	F NeverInt `json:"f,omitzero,omitempty"`
}
type CaseIgnore struct {
	F string `json:",case:ignore"`
}
type CaseStrict struct {
	F string `json:",case:strict"`
}

// Pool has a value of every type that the random test builds structs from.
var Pool = []any{
	Letter(0), Level(0), Text(""), List(nil), Hash{}, Pair{}, Optional{}, Loud{}, Quiet{}, QuietText{}, Key(""), TextKey(""),
	QuietKey(0), Mixed{}, Uint{}, Never(nil), NeverInt(0),
	time.Duration(0), time.Time{}, netip.Addr{}, json.Number("0"), json.RawMessage("1"),
}

type Case struct {
	Write []any    // values
	Read  []string // JSON, read into the type of the first value
}

// All is keyed by type name. Values are given as they are, not as pointers, so nothing in them is
// addressable unless they hold a pointer.
var All = map[string]Case{
	"NilSlice":             {[]any{NilSlice{}, NilSlice{[]int{1}}}, []string{`{"f":[1]}`}},
	"NilSliceEmpty":        {[]any{NilSliceEmpty{}, NilSliceEmpty{[]int{}}, NilSliceEmpty{[]int{1}}}, nil},
	"NilSliceZero":         {[]any{NilSliceZero{}, NilSliceZero{[]int{}}, NilSliceZero{[]int{1}}}, nil},
	"NilBytes":             {[]any{NilBytes{}, NilBytes{[]byte("a")}}, nil},
	"NilNamed":             {[]any{NilNamed{}}, nil},
	"NilInner":             {[]any{NilInner{[][]int{nil}}}, nil},
	"NilPointer":           {[]any{NilPointer{}, NilPointer{new([]int)}}, nil},
	"NilMap":               {[]any{NilMap{}, NilMap{many[string](1)}}, nil},
	"MapInner":             {[]any{MapInner{[]map[string]int{nil}}, MapInner{[]map[string]int{many[string](1)}}}, nil},
	"MapOrder":             {[]any{MapOrder{}, MapOrder{many[string](1)}}, nil},
	"MapKey":               {[]any{MapKey{map[Key]int{"a": 1}}, MapKey{many[Key](1)}}, []string{`{"f":{"a":1}}`}},
	"MapTextKey":           {[]any{MapTextKey{}, MapTextKey{map[TextKey]int{"a": 1}}, MapTextKey{many[TextKey](1)}}, []string{`{"f":{"a":1}}`}},
	"EmptyInt":             {[]any{EmptyInt{}, EmptyInt{1}}, nil},
	"EmptyFloat":           {[]any{EmptyFloat{}, EmptyFloat{1}}, nil},
	"EmptyBool":            {[]any{EmptyBool{}, EmptyBool{true}}, nil},
	"EmptyLevel":           {[]any{EmptyLevel{}, EmptyLevel{1}}, nil},
	"EmptyQuoted":          {[]any{EmptyQuoted{}, EmptyQuoted{1}}, []string{`{"f":"1"}`}},
	"EmptyString":          {[]any{EmptyString{}, EmptyString{"a"}}, nil},
	"EmptyText":            {[]any{EmptyText{}, EmptyText{"a"}}, nil},
	"EmptyNumber":          {[]any{EmptyNumber{}, EmptyNumber{"0"}, EmptyNumber{"1"}}, nil},
	"EmptyIntPointer":      {[]any{EmptyIntPointer{}, EmptyIntPointer{new(int)}}, nil},
	"EmptyStringPointer":   {[]any{EmptyStringPointer{}, EmptyStringPointer{new(string)}}, nil},
	"EmptyPairPointer":     {[]any{EmptyPairPointer{}, EmptyPairPointer{&Pair{}}}, nil},
	"EmptyOptionalPointer": {[]any{EmptyOptionalPointer{}, EmptyOptionalPointer{&Optional{}}}, nil},
	"EmptyPair":            {[]any{EmptyPair{}}, nil},
	"EmptyOptional":        {[]any{EmptyOptional{}}, nil},
	"EmptyAny":             {[]any{EmptyAny{}, EmptyAny{0}, EmptyAny{""}}, nil},
	"EmptyTime":            {[]any{EmptyTime{}}, nil},
	"EmptyTimePointer":     {[]any{EmptyTimePointer{}, EmptyTimePointer{&time.Time{}}}, nil},
	"EmptyBig":             {[]any{EmptyBig{}, EmptyBig{big.NewInt(0)}}, nil},
	"EmptyAddr":            {[]any{EmptyAddr{}}, nil},
	"EmptyNothing":         {[]any{EmptyNothing{}}, nil},
	"EmptyRaw":             {[]any{EmptyRaw{}, EmptyRaw{json.RawMessage("1")}, EmptyRaw{json.RawMessage("{}")}}, nil},
	"EmptyZero":            {[]any{EmptyZero{}, EmptyZero{1}}, nil},
	"EmptyArray":           {[]any{EmptyArray{}}, []string{`{"f":[1]}`}},
	"Wait":                 {[]any{Wait{}, Wait{1}}, []string{`{"f":1}`}},
	"WaitSlice":            {[]any{WaitSlice{}, WaitSlice{[]time.Duration{1}}}, nil},
	"ByteArray":            {[]any{ByteArray{}}, []string{`{"f":[1,2,3,4]}`}},
	"ByteArrayNamed":       {[]any{ByteArrayNamed{}}, nil},
	"Letters":              {[]any{Letters{[]Letter("a")}}, []string{`{"f":"YQ=="}`}},
	"LetterArray":          {[]any{LetterArray{}}, []string{`{"f":[1,2,3,4]}`, `{"f":[1]}`}},
	"QuotedInt":            {[]any{QuotedInt{1}}, []string{`{"f":"1"}`}},
	"QuotedIntPointer":     {[]any{QuotedIntPointer{}, QuotedIntPointer{new(int)}}, []string{`{"f":"1"}`}},
	"QuotedString":         {[]any{QuotedString{"a"}}, []string{`{"f":"\"a\""}`}},
	"QuotedBool":           {[]any{QuotedBool{true}}, []string{`{"f":"true"}`}},
	"QuotedSlice":          {[]any{QuotedSlice{[]int{1}}}, nil},
	"QuotedStruct":         {[]any{QuotedStruct{}}, nil},
	"HasLoud":              {[]any{HasLoud{}, &HasLoud{}}, []string{`{"f":1}`}},
	"HasQuiet":             {[]any{HasQuiet{}, &HasQuiet{}}, []string{`{"f":1}`}},
	"HasQuietText":         {[]any{HasQuietText{}, &HasQuietText{}}, nil},
	"HasQuietPointer":      {[]any{HasQuietPointer{}, HasQuietPointer{&Quiet{}}}, nil},
	"HasQuietSlice":        {[]any{HasQuietSlice{}, HasQuietSlice{[]Quiet{{}}}}, nil},
	"HasQuietMap":          {[]any{HasQuietMap{map[string]Quiet{"a": {}}}, HasQuietMap{many[string](Quiet{})}}, nil},
	"NoNameTagged":         {[]any{NoNameTagged{}, NoNameTagged{"a"}}, []string{`{"error":"a"}`, `{"err_or":"a"}`}},
	"QuietArray":           {[]any{QuietArray{}, QuietArray{&[1]Quiet{}}}, []string{`{"f":[]}`}},
	"ZeroBytes":            {[]any{ZeroBytes{}}, []string{`{"f":[]}`}},
	"EmptyArrayPointer":    {[]any{EmptyArrayPointer{}, EmptyArrayPointer{&[2]int{}}}, []string{`{"f":[1]}`}},
	"TagEmbeddedZero":      {[]any{TagEmbeddedZero{}}, nil},
	"ReadArray":            {[]any{ReadArray{}}, []string{`{"f":[1]}`}},
	"TagTypo":              {[]any{TagTypo{}}, nil},
	"TagUnexported":        {[]any{TagUnexported{}}, []string{`{"g":1}`}},
	"TagTwice":             {[]any{TagTwice{}}, nil},
	"TagFormatText":        {[]any{TagFormatText{}}, nil},
	"TagFormat":            {[]any{TagFormat{}}, nil},
	"TagInline":            {[]any{TagInline{}}, []string{`{"c":"a"}`}},
	"TagEmbedded":          {[]any{TagEmbedded{}}, nil},
	"EmbedsText":           {[]any{EmbedsText{}}, nil},
	"TagIgnored":           {[]any{TagIgnored{}}, []string{`{"F":1}`}},
	"Pair":                 {[]any{Pair{}}, []string{`{"a":1}`}},
	"QuietText":            {[]any{&QuietText{}}, []string{`{"n":1}`}},
	"Nothing":              {[]any{Nothing{}}, []string{`{}`}},
	"Optional":             {[]any{Optional{}, Optional{1, "a"}}, nil},
	"OnlyReads":            {[]any{OnlyReads{}}, []string{`{"by":"a"}`}},
	"EmbedsOnlyReads":      {[]any{EmbedsOnlyReads{}}, []string{`{"g":1}`}},
	"OnlyWrites":           {[]any{OnlyWrites{}}, []string{`{"by":"a"}`}},
	"EmbedsOnlyWrites":     {[]any{EmbedsOnlyWrites{}}, []string{`{"g":1}`}},
	"NamedTypo":            {[]any{NamedTypo{}}, nil},
	"NamedTwice":           {[]any{NamedTwice{}}, nil},
	"Named":                {[]any{Named{}}, []string{`{"o":{"a":1}}`}},
	"NamedHidden":          {[]any{NamedHidden{}}, []string{`{"o":{"c":"a"}}`}},
	"Blank":                {[]any{Blank{}}, []string{`{"a":1}`}},
	"EmptyHoldsPointer":    {[]any{EmptyHoldsPointer{}, EmptyHoldsPointer{HoldsPointer{&Pair{}}}}, nil},
	"MapQuietKey":          {[]any{MapQuietKey{map[QuietKey]int{1: 1}}, MapQuietKey{numbers(func(i int) QuietKey { return QuietKey(i) })}}, nil},
	"MapBig":               {[]any{MapBig{map[*big.Int]int{big.NewInt(1): 1}}, MapBig{numbers(func(i int) *big.Int { return big.NewInt(int64(i)) })}}, nil},
	"MapTime":              {[]any{MapTime{map[time.Time]int{{}: 1}}, MapTime{numbers(func(i int) time.Time { return time.Date(2000+i, 1, 1, 0, 0, 0, 0, time.UTC) })}}, []string{`{"f":{"2020-01-01T00:00:00Z":1}}`}},
	"Mixed":                {[]any{&Mixed{}}, []string{`{"n":1}`}},
	"HasMixed":             {[]any{HasMixed{}, &HasMixed{}}, nil},
	"Uint":                 {[]any{Uint{}}, []string{`{"f":[1]}`}},
	"NeverZero":            {[]any{NeverZero{}, NeverZero{Never{}}}, nil},
	"NeverZeroInt":         {[]any{NeverZeroInt{}, NeverZeroInt{1}}, nil},
	"CaseIgnore":           {[]any{CaseIgnore{}}, []string{`{"F":"a"}`, `{"f":"a"}`}},
	"CaseStrict":           {[]any{CaseStrict{}}, []string{`{"F":"a"}`, `{"f":"a"}`}},
}

func numbers[K comparable](key func(int) K) map[K]int {
	m := map[K]int{}
	for i := range 26 {
		m[key(i)] = i
	}
	return m
}

func many[K ~string, V any](v V) map[K]V {
	m := map[K]V{}
	for c := 'a'; c <= 'z'; c++ {
		m[K(c)] = v
	}
	return m
}
