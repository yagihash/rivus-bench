use crate::bench::{sink, source, sink_string, source_string};
use crate::api::{Op, S_Op};

pub struct A4 { pub c: i64 }

impl Op for A4 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u4() {
    let o: &dyn Op = &A4 { c: 14 };
    sink(4, o.apply(source(4)));
}

pub struct A5 { pub c: i64 }

impl Op for A5 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u5() {
    let o: &dyn Op = &A5 { c: 15 };
    sink(5, o.apply(source(5)));
}

pub struct A6 { pub c: i64 }

impl Op for A6 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u6() {
    let o: &dyn Op = &A6 { c: 16 };
    sink(6, o.apply(source(6)));
}

pub struct A7 { pub c: i64 }

impl Op for A7 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u7() {
    let o: &dyn Op = &A7 { c: 17 };
    sink(7, o.apply(source(7)));
}

pub struct S_A4 { pub c: String }

impl S_Op for S_A4 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u4() {
    let o: &dyn S_Op = &S_A4 { c: "14".to_string() };
    sink_string(4, &o.apply(source_string(4)));
}

pub struct S_A5 { pub c: String }

impl S_Op for S_A5 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u5() {
    let o: &dyn S_Op = &S_A5 { c: "15".to_string() };
    sink_string(5, &o.apply(source_string(5)));
}

pub struct S_A6 { pub c: String }

impl S_Op for S_A6 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u6() {
    let o: &dyn S_Op = &S_A6 { c: "16".to_string() };
    sink_string(6, &o.apply(source_string(6)));
}

pub struct S_A7 { pub c: String }

impl S_Op for S_A7 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u7() {
    let o: &dyn S_Op = &S_A7 { c: "17".to_string() };
    sink_string(7, &o.apply(source_string(7)));
}
