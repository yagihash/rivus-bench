package main

import "reflect"

type T struct{}

func (T) M(n int) int { return n }

func add(n int) int { return n }

func main() {
	args := []reflect.Value{reflect.ValueOf(1)}
	f := reflect.ValueOf(add)
	f.Call(args)
	g := reflect.ValueOf(T{}).MethodByName("M")
	g.Call(args)
	h := reflect.ValueOf(T{}).Method(0)
	h.CallSlice(args)
	reflect.ValueOf(add).Call(args)
}
