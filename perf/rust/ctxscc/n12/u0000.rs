use crate::ctx::{Ctx, each, s_Ctx, s_each};
use crate::u0001::{f5, s_f5};

pub fn f0(c: &mut Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    if n > 0 {
        f1(c, n - 1);
    }
}

pub fn f1(c: &mut Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f2(c, n - 1));
    }
}

pub fn f2(c: &mut Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    if n > 0 {
        f3(c, n - 1);
    }
}

pub fn f3(c: &mut Ctx, n: i64) {
    c.a5.extend(c.a4.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f4(c, n - 1));
    }
}

pub fn f4(c: &mut Ctx, n: i64) {
    c.a6.extend(c.a0.iter().cloned());
    if n > 0 {
        f5(c, n - 1);
    }
}

pub fn s_f0(c: &mut s_Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    if n > 0 {
        s_f1(c, n - 1);
    }
}

pub fn s_f1(c: &mut s_Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f2(c, n - 1));
    }
}

pub fn s_f2(c: &mut s_Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    if n > 0 {
        s_f3(c, n - 1);
    }
}

pub fn s_f3(c: &mut s_Ctx, n: i64) {
    c.a5.extend(c.a4.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f4(c, n - 1));
    }
}

pub fn s_f4(c: &mut s_Ctx, n: i64) {
    c.a6.extend(c.a0.iter().cloned());
    if n > 0 {
        s_f5(c, n - 1);
    }
}
