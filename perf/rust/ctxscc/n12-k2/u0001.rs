use crate::ctx::{Ctx, each, s_Ctx, s_each};
use crate::u0000::{f0, s_f0};
use crate::u0002::{f10, s_f10};

pub fn f5(c: &mut Ctx, n: i64) {
    c.a0.extend(c.a3.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f6(c, n - 1));
        f0(c, n - 12);
    }
}

pub fn f6(c: &mut Ctx, n: i64) {
    c.a3.extend(c.a2.iter().cloned());
    if n > 0 {
        f7(c, n - 1);
        f0(c, n - 12);
    }
}

pub fn f7(c: &mut Ctx, n: i64) {
    c.a2.extend(c.a1.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f8(c, n - 1));
        f0(c, n - 12);
    }
}

pub fn f8(c: &mut Ctx, n: i64) {
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        f9(c, n - 1);
        f0(c, n - 12);
    }
}

pub fn f9(c: &mut Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f10(c, n - 1));
        f0(c, n - 12);
    }
}

pub fn s_f5(c: &mut s_Ctx, n: i64) {
    c.a0.extend(c.a3.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f6(c, n - 1));
        s_f0(c, n - 12);
    }
}

pub fn s_f6(c: &mut s_Ctx, n: i64) {
    c.a3.extend(c.a2.iter().cloned());
    if n > 0 {
        s_f7(c, n - 1);
        s_f0(c, n - 12);
    }
}

pub fn s_f7(c: &mut s_Ctx, n: i64) {
    c.a2.extend(c.a1.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f8(c, n - 1));
        s_f0(c, n - 12);
    }
}

pub fn s_f8(c: &mut s_Ctx, n: i64) {
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        s_f9(c, n - 1);
        s_f0(c, n - 12);
    }
}

pub fn s_f9(c: &mut s_Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f10(c, n - 1));
        s_f0(c, n - 12);
    }
}
