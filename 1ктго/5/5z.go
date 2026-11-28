package main

import (
	"fmt"
	"strings"
)

func isUnique(s string) bool {
	seen := make(map[rune]struct{})
	for _, r := range strings.ToLower(s) {
		if _, ok := seen[r]; ok {
			return false
		}
		seen[r] = struct{}{}
	}
	return true
}

func main() {
	for _, s := range []string{"abcd", "abCdefAaf", "aabcd"} {
		fmt.Printf("%s — %t\n", s, isUnique(s))
	}
}
