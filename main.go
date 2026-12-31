// Command jsonv2-check finds Go types whose JSON changes, or fails, when code moves from
// encoding/json to encoding/json/v2.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/Urthella/jsonv2-check/check"
)

func main() { singlechecker.Main(check.Analyzer) }
