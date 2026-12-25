use crate::bench::{sink, sink_string};
use std::fmt;
use crate::drive::Numer;
use crate::sites0000::*;

pub struct C10 {
    pub v: i64,
}

impl Numer for C10 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket10(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site2(pool, 10);
    sink(10, v);
}

pub struct S_C10 {
    pub v: String,
}

impl fmt::Display for S_C10 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket10(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site2(pool, 10);
    sink_string(10, &v);
}

pub struct C11 {
    pub v: i64,
}

impl Numer for C11 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket11(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site3(pool, 11);
    sink(11, v);
}

pub struct S_C11 {
    pub v: String,
}

impl fmt::Display for S_C11 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket11(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site3(pool, 11);
    sink_string(11, &v);
}
