package main

import "fmt"

func site0(pool []Numer, b int) int {
	s := 0
	for j := range 1 {
		s += pool[(b+j)%3].Num()
	}
	return s
}

func s_site0(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 1 {
		s += pool[(b+j)%3].String()
	}
	return s
}
