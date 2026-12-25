package main

import "fmt"

func site0(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site0(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site1(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site1(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site2(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site2(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site3(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site3(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}

func site4(pool []Numer, b int) int {
	s := 0
	for j := range 2 {
		s += pool[(b+j)%12].Num()
	}
	return s
}

func s_site4(pool []fmt.Stringer, b int) string {
	s := ""
	for j := range 2 {
		s += pool[(b+j)%12].String()
	}
	return s
}
