use crate::bench::{sink, source, sink_string, source_string};
use crate::api::{Op, S_Op};

pub struct A8 { pub c: i64 }

impl Op for A8 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u8() {
    let o: &dyn Op = &A8 { c: 18 };
    sink(8, o.apply(source(8)));
}

pub struct A9 { pub c: i64 }

impl Op for A9 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u9() {
    let o: &dyn Op = &A9 { c: 19 };
    sink(9, o.apply(source(9)));
}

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

pub struct S_A8 { pub c: String }

impl S_Op for S_A8 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u8() {
    let o: &dyn S_Op = &S_A8 { c: "18".to_string() };
    sink_string(8, &o.apply(source_string(8)));
}

pub struct S_A9 { pub c: String }

impl S_Op for S_A9 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u9() {
    let o: &dyn S_Op = &S_A9 { c: "19".to_string() };
    sink_string(9, &o.apply(source_string(9)));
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
