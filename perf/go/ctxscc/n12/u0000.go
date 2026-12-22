package main

import "maps"

func f0(c *Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		f1(c, n-1)
	}
}

func f1(c *Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		each(1, func(int) { f2(c, n-1) })
	}
}

func f2(c *Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		f3(c, n-1)
	}
}

func f3(c *Ctx, n int) {
	maps.Copy(c.a5, c.a4)
	if n > 0 {
		each(1, func(int) { f4(c, n-1) })
	}
}

func f4(c *Ctx, n int) {
	maps.Copy(c.a6, c.a0)
	if n > 0 {
		f5(c, n-1)
	}
}

func s_f0(c *s_Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		s_f1(c, n-1)
	}
}

func s_f1(c *s_Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		s_each(1, func(int) { s_f2(c, n-1) })
	}
}

func s_f2(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		s_f3(c, n-1)
	}
}

func s_f3(c *s_Ctx, n int) {
	maps.Copy(c.a5, c.a4)
	if n > 0 {
		s_each(1, func(int) { s_f4(c, n-1) })
	}
}

func s_f4(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a0)
	if n > 0 {
		s_f5(c, n-1)
	}
}
