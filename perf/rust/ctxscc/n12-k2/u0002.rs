use crate::ctx::{Ctx, each, s_Ctx, s_each};
use crate::u0000::{f0, s_f0};

pub fn f10(c: &mut Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    if n > 0 {
        f11(c, n - 1);
        f0(c, n - 12);
    }
}

pub fn f11(c: &mut Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f0(c, n - 1));
        f0(c, n - 12);
    }
}

pub fn s_f10(c: &mut s_Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    if n > 0 {
        s_f11(c, n - 1);
        s_f0(c, n - 12);
    }
}

pub fn s_f11(c: &mut s_Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f0(c, n - 1));
        s_f0(c, n - 12);
    }
}
