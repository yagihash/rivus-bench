use crate::bench::{sink, sink_string};
use std::fmt;
use crate::drive::Numer;
use crate::sites0000::*;
use crate::sites0001::*;

pub struct C5 {
    pub v: i64,
}

impl Numer for C5 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket5(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site5(pool, 5);
    sink(5, v);
}

pub struct S_C5 {
    pub v: String,
}

impl fmt::Display for S_C5 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket5(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site5(pool, 5);
    sink_string(5, &v);
}

pub struct C6 {
    pub v: i64,
}

impl Numer for C6 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket6(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site6(pool, 6);
    sink(6, v);
}

pub struct S_C6 {
    pub v: String,
}

impl fmt::Display for S_C6 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket6(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site6(pool, 6);
    sink_string(6, &v);
}

pub struct C7 {
    pub v: i64,
}

impl Numer for C7 {
    fn num(&self) -> i64 {
        1
    }
}

pub fn bucket7(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site7(pool, 7);
    sink(7, v);
}

pub struct S_C7 {
    pub v: String,
}

impl fmt::Display for S_C7 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a")
    }
}

pub fn s_bucket7(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site7(pool, 7);
    sink_string(7, &v);
}

pub struct C8 {
    pub v: i64,
}

impl Numer for C8 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket8(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site0(pool, 8);
    sink(8, v);
}

pub struct S_C8 {
    pub v: String,
}

impl fmt::Display for S_C8 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket8(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site0(pool, 8);
    sink_string(8, &v);
}

pub struct C9 {
    pub v: i64,
}

impl Numer for C9 {
    fn num(&self) -> i64 {
        self.v
    }
}

pub fn bucket9(pool: &[&dyn Numer]) {
    let mut v = 0;
    v += site1(pool, 9);
    sink(9, v);
}

pub struct S_C9 {
    pub v: String,
}

impl fmt::Display for S_C9 {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.v)
    }
}

pub fn s_bucket9(pool: &[&dyn fmt::Display]) {
    let mut v = String::new();
    v += &s_site1(pool, 9);
    sink_string(9, &v);
}
