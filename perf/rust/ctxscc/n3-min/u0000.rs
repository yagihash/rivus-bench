use crate::ctx::{Ctx, each, s_Ctx, s_each};

pub fn f0(c: &mut Ctx, n: i64) {
    c.a1.extend(c.w.iter().cloned());
    if n > 0 {
        f1(c, n - 1);
    }
}

pub fn f1(c: &mut Ctx, n: i64) {
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        f2(c, n - 1);
    }
}

pub fn f2(c: &mut Ctx, n: i64) {
    c.a1.extend(c.w.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f0(c, n - 1));
    }
}

pub fn s_f0(c: &mut s_Ctx, n: i64) {
    c.a1.extend(c.w.iter().cloned());
    if n > 0 {
        s_f1(c, n - 1);
    }
}

pub fn s_f1(c: &mut s_Ctx, n: i64) {
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        s_f2(c, n - 1);
    }
}

pub fn s_f2(c: &mut s_Ctx, n: i64) {
    c.a1.extend(c.w.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f0(c, n - 1));
    }
}
