use std::fmt;
use crate::bench::{sink, sink_string, source, source_string};
use crate::u0000::*;

pub trait Numer {
    fn num(&self) -> i64;
}

pub fn build0(objs: &mut Vec<Box<dyn Numer>>) {
    objs.push(Box::new(C0 { v: source(0) }));
    objs.push(Box::new(C1 { v: source(1) }));
    objs.push(Box::new(C2 { v: source(2) }));
}

pub fn run0(pool: &[&dyn Numer]) {
    bucket0(pool);
    bucket1(pool);
    bucket2(pool);
}

pub fn quiet0(pool: &[&dyn Numer]) {
    sink(3, pool[1].num());
}

pub fn drive() {
    let mut objs: Vec<Box<dyn Numer>> = Vec::with_capacity(3);
    build0(&mut objs);
    let pool: Vec<&dyn Numer> = objs.iter().map(|o| o.as_ref()).collect();
    run0(&pool);
    quiet0(&pool);
}

pub fn s_build0(objs: &mut Vec<Box<dyn fmt::Display>>) {
    objs.push(Box::new(S_C0 { v: source_string(0) }));
    objs.push(Box::new(S_C1 { v: source_string(1) }));
    objs.push(Box::new(S_C2 { v: source_string(2) }));
}

pub fn s_run0(pool: &[&dyn fmt::Display]) {
    s_bucket0(pool);
    s_bucket1(pool);
    s_bucket2(pool);
}

pub fn s_quiet0(pool: &[&dyn fmt::Display]) {
    sink_string(3, &pool[1].to_string());
}

pub fn s_drive() {
    let mut objs: Vec<Box<dyn fmt::Display>> = Vec::with_capacity(3);
    s_build0(&mut objs);
    let pool: Vec<&dyn fmt::Display> = objs.iter().map(|o| o.as_ref()).collect();
    s_run0(&pool);
    s_quiet0(&pool);
}
