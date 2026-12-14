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

// the locals are looked for in their own function: a name that another function sets from reflect.ValueOf is not this one
func valid() {
	w := reflect.ValueOf(1)
	w.Call(nil)
}

func param(w reflect.Value) {
	w.Call(nil)
}

// Method of a reflect.Type is not a reflect.Value
func typ() {
	t := reflect.TypeOf(1)
	m := t.Method(0)
	m.Call(nil)
}
