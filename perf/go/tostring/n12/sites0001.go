package main

import "fmt"

func site5(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site5(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site6(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site6(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site7(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site7(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}
