package main

func main() {
	v := {{source "r-id"}}src()
	{{layer "svc"}}use(v)
	{{sink "k-out"}}out(v)
	{{probe}}
}

func src() int { return 1 }
func use(int)  {}
func out(int)  {}
