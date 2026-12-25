use crate::bench::{sink, sink_string};
use std::fmt;
use crate::drive::Numer;
use crate::sites0000::*;

pub struct C0 {
    pub v: i64,
}

impl Numer for C0 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket0(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site0(pool, 0);
    sink(0, v);
}

pub struct S_C0 {
    pub v: String,
}

impl fmt::Display for S_C0 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket0(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site0(pool, 0);
    sink_string(0, &v);
}

pub struct C1 {
    pub v: i64,
}

impl Numer for C1 {
    fn num(&self) -> i64 {
        1
    }
}

pub fn bucket1(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site1(pool, 1);
    sink(1, v);
}

pub struct S_C1 {
    pub v: String,
}

impl fmt::Display for S_C1 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a")
    }
}

pub fn s_bucket1(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site1(pool, 1);
    sink_string(1, &v);
}

pub struct C2 {
    pub v: i64,
}

impl Numer for C2 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket2(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site2(pool, 2);
    sink(2, v);
}

pub struct S_C2 {
    pub v: String,
}

impl fmt::Display for S_C2 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket2(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site2(pool, 2);
    sink_string(2, &v);
}

pub struct C3 {
    pub v: i64,
}

impl Numer for C3 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket3(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site3(pool, 3);
    sink(3, v);
}

pub struct S_C3 {
    pub v: String,
}

impl fmt::Display for S_C3 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket3(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site3(pool, 3);
    sink_string(3, &v);
}

pub struct C4 {
    pub v: i64,
}

impl Numer for C4 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket4(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site4(pool, 4);
    sink(4, v);
}

pub struct S_C4 {
    pub v: String,
}

impl fmt::Display for S_C4 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket4(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site4(pool, 4);
    sink_string(4, &v);
}
