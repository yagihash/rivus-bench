package main

import "maps"

func f0(c *Ctx, n int) {
	maps.Copy(c.a4, c.w)
	maps.Copy(c.a5, c.a4)
	maps.Copy(c.a3, c.a2)
	if n > 0 {
		f1(c, n-1)
	}
}

func f1(c *Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	maps.Copy(c.a6, c.a0)
	maps.Copy(c.a2, c.a1)
	if n > 0 {
		f2(c, n-1)
	}
}

func f2(c *Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	maps.Copy(c.a0, c.a3)
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		each(1, func(int) { f0(c, n-1) })
	}
}

func s_f0(c *s_Ctx, n int) {
	maps.Copy(c.a4, c.w)
	maps.Copy(c.a5, c.a4)
	maps.Copy(c.a3, c.a2)
	if n > 0 {
		s_f1(c, n-1)
	}
}

func s_f1(c *s_Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	maps.Copy(c.a6, c.a0)
	maps.Copy(c.a2, c.a1)
	if n > 0 {
		s_f2(c, n-1)
	}
}

func s_f2(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	maps.Copy(c.a0, c.a3)
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		s_each(1, func(int) { s_f0(c, n-1) })
	}
}
