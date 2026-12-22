use std::collections::BTreeSet;

use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::f0;
use crate::u0000::s_f0;

#[derive(Default)]
pub struct Ctx {
    pub a0: BTreeSet<i64>,
    pub a1: BTreeSet<i64>,
    pub w: BTreeSet<i64>,
    pub spare: BTreeSet<i64>,
}

pub fn each(c: &mut Ctx, times: usize, body: &mut dyn FnMut(&mut Ctx)) {
    for _ in 0..times {
        body(&mut *c);
    }
}

fn sum(s: &BTreeSet<i64>) -> i64 {
    s.iter().sum()
}

pub fn drive() {
    let mut c = Ctx::default();
    c.a0.insert(source(0));
    c.a1.insert(source(1));
    c.w.insert(source(2));
    c.w = BTreeSet::from([1]);
    for _ in 0..2 {
        f0(&mut c, 3);
    }
    sink(0, sum(&c.a0));
    sink(1, sum(&c.a1));
    sink(2, sum(&c.w));
    sink(3, sum(&c.spare));
}

#[derive(Default)]
pub struct s_Ctx {
    pub a0: BTreeSet<String>,
    pub a1: BTreeSet<String>,
    pub w: BTreeSet<String>,
    pub spare: BTreeSet<String>,
}

pub fn s_each(c: &mut s_Ctx, times: usize, body: &mut dyn FnMut(&mut s_Ctx)) {
    for _ in 0..times {
        body(&mut *c);
    }
}

fn s_join(s: &BTreeSet<String>) -> String {
    s.iter().map(String::as_str).collect()
}

pub fn s_drive() {
    let mut c = s_Ctx::default();
    c.a0.insert(source_string(0));
    c.a1.insert(source_string(1));
    c.w.insert(source_string(2));
    c.w = BTreeSet::from(["a".to_string()]);
    for _ in 0..2 {
        s_f0(&mut c, 3);
    }
    sink_string(0, &s_join(&c.a0));
    sink_string(1, &s_join(&c.a1));
    sink_string(2, &s_join(&c.w));
    sink_string(3, &s_join(&c.spare));
}
