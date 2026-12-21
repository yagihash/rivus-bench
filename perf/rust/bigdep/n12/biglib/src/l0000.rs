use crate::*;

pub struct Expr0 {
    pub kind: i64,
    pub val: i64,
    pub l: Option<Box<Expr0>>,
    pub r: Option<Box<Expr0>>,
}

pub trait Visitor0 {
    fn lit(&self, v: i64) -> i64;
    fn bin(&self, a: i64, b: i64) -> i64;
}

pub fn accept0(e: Option<&Expr0>, v: &dyn Visitor0) -> i64 {
    let Some(e) = e else {
        return 2;
    };
    if e.kind == 0 {
        return v.lit(e.val);
    }
    v.bin(accept0(e.l.as_deref(), v), accept0(e.r.as_deref(), v))
}

pub fn walk0(e: Option<&Expr0>, f: &dyn Fn(i64) -> i64) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    f(e.val) + walk0(e.l.as_deref(), f) + walk0(e.r.as_deref(), f)
}

pub fn eval0(e: Option<&Expr0>) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    match e.kind {
        0 => e.val,
        1 => eval0(e.l.as_deref()) + eval0(e.r.as_deref()),
        _ => eval0(e.l.as_deref()) * eval0(e.r.as_deref()) % 2,
    }
}

pub fn depth0(e: Option<&Expr0>) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    let mut l = depth0(e.l.as_deref());
    let r = depth0(e.r.as_deref());
    if l < r {
        l = r;
    }
    l + 1
}

pub fn count0(e: Option<&Expr0>) -> i64 {
    let mut n = walk0(e, &|_| 1);
    if n > 2 {
        n = 2;
    }
    n
}
