package fix

import (
	"encoding/json"
	"time"
)

type Amount int

func (a Amount) IsZero() bool { return a < 0 }

type Pointed int

func (p *Pointed) IsZero() bool { return *p < 0 }

type A struct {
	P    Pointed         `json:"p,omitempty"`
	N    int             `json:"n,omitempty" yaml:"n,omitempty"`
	B    bool            `yaml:"b,omitempty" json:"b,omitempty"`
	Q    int             `json:",omitempty,string"`
	V    any             `json:"v,omitempty"`
	S    *string         `json:"s,omitempty"`
	E    struct{}        `json:"e,omitempty"`
	Z    *string         `json:"z,omitzero,omitempty"`
	M    Amount          `json:"m,omitempty"`
	R    json.RawMessage `json:"r,omitempty"`
	T    time.Time       `json:"t,omitempty"`
	L    []int           `json:"l,omitempty"`
	O    int             "json:\"o,omitempty\""
	X, Y int             `json:",omitempty"`
}

// What T is decides which option is right.
type Box[T any] struct {
	V T   `json:"v,omitempty"`
	P *T  `json:"p,omitempty"`
	N int `json:"n,omitempty"`
}

type G struct {
	B Box[int] `json:"b"`
	N int      `geojson:"n,omitempty" json:"n,omitempty"`
}
