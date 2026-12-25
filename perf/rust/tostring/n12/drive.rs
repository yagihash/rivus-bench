use std::fmt;
use crate::bench::{sink, sink_string, source, source_string};
use crate::u0000::*;
use crate::u0001::*;
use crate::u0002::*;

pub trait Numer {
    fn num(&self) -> i64;
}

pub fn build0(objs: &mut Vec<Box<dyn Numer>>) {
    objs.push(Box::new(C0 { v: source(0) }));
    objs.push(Box::new(C1 { v: source(1) }));
    objs.push(Box::new(C2 { v: source(2) }));
    objs.push(Box::new(C3 { v: source(3) }));
    objs.push(Box::new(C4 { v: source(4) }));
    let mut o5 = C5 { v: source(5) };
    o5.v = 1;
    objs.push(Box::new(o5));
    objs.push(Box::new(C6 { v: source(6) }));
    objs.push(Box::new(C7 { v: source(7) }));
    objs.push(Box::new(C8 { v: source(8) }));
    objs.push(Box::new(C9 { v: source(9) }));
    objs.push(Box::new(C10 { v: source(10) }));
    let mut o11 = C11 { v: source(11) };
    o11.v = 1;
    objs.push(Box::new(o11));
}

pub fn run0(pool: &[&dyn Numer]) {
    bucket0(pool);
    bucket1(pool);
    bucket2(pool);
    bucket3(pool);
    bucket4(pool);
    bucket5(pool);
    bucket6(pool);
    bucket7(pool);
    bucket8(pool);
    bucket9(pool);
    bucket10(pool);
    bucket11(pool);
}

pub fn quiet0(pool: &[&dyn Numer]) {
    sink(12, pool[1].num());
    sink(13, pool[7].num());
}

pub fn drive() {
    let mut objs: Vec<Box<dyn Numer>> = Vec::with_capacity(12);
    build0(&mut objs);
    let pool: Vec<&dyn Numer> = objs.iter().map(|o| o.as_ref()).collect();
    run0(&pool);
    quiet0(&pool);
}

pub fn s_build0(objs: &mut Vec<Box<dyn fmt::Display>>) {
    objs.push(Box::new(S_C0 { v: source_string(0) }));
    objs.push(Box::new(S_C1 { v: source_string(1) }));
    objs.push(Box::new(S_C2 { v: source_string(2) }));
    objs.push(Box::new(S_C3 { v: source_string(3) }));
    objs.push(Box::new(S_C4 { v: source_string(4) }));
    let mut o5 = S_C5 { v: source_string(5) };
    o5.v = "a".to_string();
    objs.push(Box::new(o5));
    objs.push(Box::new(S_C6 { v: source_string(6) }));
    objs.push(Box::new(S_C7 { v: source_string(7) }));
    objs.push(Box::new(S_C8 { v: source_string(8) }));
    objs.push(Box::new(S_C9 { v: source_string(9) }));
    objs.push(Box::new(S_C10 { v: source_string(10) }));
    let mut o11 = S_C11 { v: source_string(11) };
    o11.v = "a".to_string();
    objs.push(Box::new(o11));
}

pub fn s_run0(pool: &[&dyn fmt::Display]) {
    s_bucket0(pool);
    s_bucket1(pool);
    s_bucket2(pool);
    s_bucket3(pool);
    s_bucket4(pool);
    s_bucket5(pool);
    s_bucket6(pool);
    s_bucket7(pool);
    s_bucket8(pool);
    s_bucket9(pool);
    s_bucket10(pool);
    s_bucket11(pool);
}

pub fn s_quiet0(pool: &[&dyn fmt::Display]) {
    sink_string(12, &pool[1].to_string());
    sink_string(13, &pool[7].to_string());
}

pub fn s_drive() {
    let mut objs: Vec<Box<dyn fmt::Display>> = Vec::with_capacity(12);
    s_build0(&mut objs);
    let pool: Vec<&dyn fmt::Display> = objs.iter().map(|o| o.as_ref()).collect();
    s_run0(&pool);
    s_quiet0(&pool);
}
