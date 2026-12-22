package main

import "maps"

func f0(c *Ctx, n int) {
	maps.Copy(c.a1, c.w)
	if n > 0 {
		f1(c, n-1)
	}
}

func f1(c *Ctx, n int) {
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		f2(c, n-1)
	}
}

func f2(c *Ctx, n int) {
	maps.Copy(c.a1, c.w)
	if n > 0 {
		each(1, func(int) { f0(c, n-1) })
	}
}

func s_f0(c *s_Ctx, n int) {
	maps.Copy(c.a1, c.w)
	if n > 0 {
		s_f1(c, n-1)
	}
}

func s_f1(c *s_Ctx, n int) {
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		s_f2(c, n-1)
	}
}

func s_f2(c *s_Ctx, n int) {
	maps.Copy(c.a1, c.w)
	if n > 0 {
		s_each(1, func(int) { s_f0(c, n-1) })
	}
}
