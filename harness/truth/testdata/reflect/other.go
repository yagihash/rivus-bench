package main

import "reflect"

type caller struct{}

func (caller) Call(a []reflect.Value) {}

func main() {
	var c caller
	c.Call(nil)
	v := reflect.ValueOf(1)
	v = c
	v.Call(nil)
}

func cycles() {
	f := reflect.ValueOf(1)
	f = f
	f.Call(nil)
	a := reflect.ValueOf(1)
	b := a
	a = b
	a.Call(nil)
}
