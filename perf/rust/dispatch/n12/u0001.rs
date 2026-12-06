use crate::bench::{sink, source, sink_string, source_string};
use crate::u0000::{Op, S_Op};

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
