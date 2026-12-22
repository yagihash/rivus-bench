use std::collections::BTreeSet;

use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::f0;
use crate::u0000::s_f0;

#[derive(Default)]
pub struct Ctx {
    pub a0: BTreeSet<i64>,
    pub a1: BTreeSet<i64>,
    pub a2: BTreeSet<i64>,
    pub a3: BTreeSet<i64>,
    pub a4: BTreeSet<i64>,
    pub a5: BTreeSet<i64>,
    pub a6: BTreeSet<i64>,
    pub a7: BTreeSet<i64>,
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
    c.a2.insert(source(2));
    c.a3.insert(source(3));
    c.a4.insert(source(4));
    c.a5.insert(source(5));
    c.a6.insert(source(6));
    c.a7.insert(source(7));
    c.w.insert(source(8));
    c.w = BTreeSet::from([1]);
    for _ in 0..8 {
        f0(&mut c, 12);
    }
    sink(0, sum(&c.a0));
    sink(1, sum(&c.a1));
    sink(2, sum(&c.a2));
    sink(3, sum(&c.a3));
    sink(4, sum(&c.a4));
    sink(5, sum(&c.a5));
    sink(6, sum(&c.a6));
    sink(7, sum(&c.a7));
    sink(8, sum(&c.w));
    sink(9, sum(&c.spare));
}

#[derive(Default)]
pub struct s_Ctx {
    pub a0: BTreeSet<String>,
    pub a1: BTreeSet<String>,
    pub a2: BTreeSet<String>,
    pub a3: BTreeSet<String>,
    pub a4: BTreeSet<String>,
    pub a5: BTreeSet<String>,
    pub a6: BTreeSet<String>,
    pub a7: BTreeSet<String>,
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
    c.a2.insert(source_string(2));
    c.a3.insert(source_string(3));
    c.a4.insert(source_string(4));
    c.a5.insert(source_string(5));
    c.a6.insert(source_string(6));
    c.a7.insert(source_string(7));
    c.w.insert(source_string(8));
    c.w = BTreeSet::from(["a".to_string()]);
    for _ in 0..8 {
        s_f0(&mut c, 12);
    }
    sink_string(0, &s_join(&c.a0));
    sink_string(1, &s_join(&c.a1));
    sink_string(2, &s_join(&c.a2));
    sink_string(3, &s_join(&c.a3));
    sink_string(4, &s_join(&c.a4));
    sink_string(5, &s_join(&c.a5));
    sink_string(6, &s_join(&c.a6));
    sink_string(7, &s_join(&c.a7));
    sink_string(8, &s_join(&c.w));
    sink_string(9, &s_join(&c.spare));
}
