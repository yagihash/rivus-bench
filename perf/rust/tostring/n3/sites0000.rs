use std::fmt;
use crate::drive::Numer;

pub fn site0(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site0(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site1(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site1(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site2(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site2(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site3(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site3(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site4(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site4(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site5(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site5(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site6(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site6(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}

pub fn site7(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..2 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site7(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..2 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}
