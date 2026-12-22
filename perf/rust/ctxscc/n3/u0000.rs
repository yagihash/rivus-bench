use crate::ctx::{Ctx, each, s_Ctx, s_each};

pub fn f0(c: &mut Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    c.a5.extend(c.a4.iter().cloned());
    c.a3.extend(c.a2.iter().cloned());
    if n > 0 {
        f1(c, n - 1);
    }
}

pub fn f1(c: &mut Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    c.a6.extend(c.a0.iter().cloned());
    c.a2.extend(c.a1.iter().cloned());
    if n > 0 {
        f2(c, n - 1);
    }
}

pub fn f2(c: &mut Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    c.a0.extend(c.a3.iter().cloned());
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        each(c, 1, &mut |c| f0(c, n - 1));
    }
}

pub fn s_f0(c: &mut s_Ctx, n: i64) {
    c.a4.extend(c.w.iter().cloned());
    c.a5.extend(c.a4.iter().cloned());
    c.a3.extend(c.a2.iter().cloned());
    if n > 0 {
        s_f1(c, n - 1);
    }
}

pub fn s_f1(c: &mut s_Ctx, n: i64) {
    c.a7.extend(c.a6.iter().cloned());
    c.a6.extend(c.a0.iter().cloned());
    c.a2.extend(c.a1.iter().cloned());
    if n > 0 {
        s_f2(c, n - 1);
    }
}

pub fn s_f2(c: &mut s_Ctx, n: i64) {
    c.a6.extend(c.a5.iter().cloned());
    c.a0.extend(c.a3.iter().cloned());
    c.a1.extend(c.a0.iter().cloned());
    if n > 0 {
        s_each(c, 1, &mut |c| s_f0(c, n - 1));
    }
}
