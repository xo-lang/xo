// Package keep imports what the twin uses, so that `go mod vendor` keeps
// it in vendor/.
package keep

import (
	_ "github.com/nlpodyssey/safetensors"
	_ "github.com/x448/float16"
)
