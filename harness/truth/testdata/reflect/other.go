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
