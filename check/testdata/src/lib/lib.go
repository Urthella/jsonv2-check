package lib

// Reply is in another package, so what it does is reported at the call.
type Reply struct {
	Items []string `json:"items"`
	Next  *Reply   `json:"next,omitempty"`
}

type Item struct {
	Tags []string `json:"tags"`
}
