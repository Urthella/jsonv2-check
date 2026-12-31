package calls

import (
	"encoding/json"
	"io"
	"lib"
	"time"
)

type Quiet struct{ N int }

func (*Quiet) MarshalJSON() ([]byte, error) { return []byte(`"quiet"`), nil }

type Untagged struct {
	Name string   // want `Untagged: with no name in the tag, v2 reads only "Name", "Tags"; v1 also reads any other case, such as "name"`
	Tags []string // want `Untagged.Tags: a nil slice`
}

type OnlyWritten struct{ Name string }

type closed struct{ a int }

type TextKey string

func (TextKey) MarshalText() ([]byte, error) { return nil, nil }

type Grade int

func (Grade) MarshalJSON() ([]byte, error) { return nil, nil }

type inner struct {
	A int   `json:"a,omitempty"` // want `inner.A: omitempty leaves out 0`
	G Grade `json:"g,omitempty"` // want `inner.G: omitempty looks at the Go value`
}

type deep struct {
	F inner `json:"f,omitempty"`
}

type wraps struct{ inner }

type P struct{ Q Quiet }

type embeds struct {
	*P
	R Quiet // want `embeds.R: Quiet is not addressable here`
}

type tree map[string]tree

func f(w io.Writer, r io.Reader, v any) error {
	json.Marshal([]string(nil))              // want `the value: a nil slice`
	json.MarshalIndent(time.Second, "", " ") // want `the value: time.Duration`
	json.Marshal(Quiet{})                    // want `the value: Quiet is not addressable here, so v1 ignores its pointer-receiver`
	json.Marshal(&Quiet{})
	json.Marshal(closed{}) // want `closed: v2 refuses this type: it has no exported fields`
	json.NewEncoder(w).Encode(Untagged{})
	json.NewEncoder(w).Encode(OnlyWritten{})
	var u Untagged
	json.NewDecoder(r).Decode(&u)
	json.Marshal(lib.Reply{}) // want `lib.Reply.Items: a nil slice`
	json.Marshal(&lib.Reply{})
	json.Marshal(lib.Item{}) // want `lib.Item.Tags: a nil slice`
	json.Marshal(&lib.Item{})
	json.Marshal(wraps{})
	json.Marshal(struct{}{})
	json.Marshal(embeds{})
	json.Unmarshal(nil, new(map[TextKey]int))
	json.Marshal(tree{}) // want `the value: a nil map` `the value: v1 sorts`
	json.Marshal(v)      // want `not checked: what is encoded here is not known, because it is an interface, a type parameter or a call through a function value; also at calls.go:73, calls.go:75, calls.go:76, calls.go:84, calls.go:88`
	json.Valid(nil)
	(json.Marshal)(1)
	marshal := json.Marshal
	marshal(1)
	json.Unmarshal(two())
	return w2(json.NewEncoder(w).Encode)
}

func two() ([]byte, any) { return nil, nil }

func w2(encode func(any) error) error { return encode(1) }

func generic[T any](v T) {
	json.Marshal(v)
}

type box[T any] struct {
	V T `json:"v,omitempty"`
}
