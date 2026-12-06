use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::{Op, S_Op};

pub struct A10 { pub c: i64 }

impl Op for A10 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u10() {
    let o: &dyn Op = &A10 { c: 20 };
    sink(10, o.apply(source(10)));
}

pub struct A11 { pub c: i64 }

impl Op for A11 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u11() {
    let o: &dyn Op = &A11 { c: 21 };
    sink(11, o.apply(source(11)));
}

pub struct S_A10 { pub c: String }

impl S_Op for S_A10 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u10() {
    let o: &dyn S_Op = &S_A10 { c: "20".to_string() };
    sink_string(10, &o.apply(source_string(10)));
}

pub struct S_A11 { pub c: String }

impl S_Op for S_A11 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u11() {
    let o: &dyn S_Op = &S_A11 { c: "21".to_string() };
    sink_string(11, &o.apply(source_string(11)));
}
