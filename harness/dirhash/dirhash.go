// Package dirhash is the hash of go.sum, for the Go module caches that the harness writes and checks (harness/axes, and the scale
// shapes whose dependency stands in a module cache). Go standard library only.
package dirhash

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// H1 is the "h1:" hash of go.sum (golang.org/x/mod/sumdb/dirhash.Hash1) of files whose names are in byte order.
func H1(names []string, read func(name string) ([]byte, error)) (string, error) {
	var list strings.Builder
	for _, n := range names {
		b, err := read(n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&list, "%x  %s\n", sha256.Sum256(b), n)
	}
	sum := sha256.Sum256([]byte(list.String()))
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:]), nil
}
