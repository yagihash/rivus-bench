use std::fmt;
use crate::drive::Numer;

pub fn site0(pool: &[&dyn Numer], b: usize) -> i64 {
    let mut s = 0;
    for j in 0..1 {
        s += pool[(b + j) % 3].num();
    }
    s
}

pub fn s_site0(pool: &[&dyn fmt::Display], b: usize) -> String {
    let mut s = String::new();
    for j in 0..1 {
        s += &pool[(b + j) % 3].to_string();
    }
    s
}
