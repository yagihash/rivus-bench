use crate::bench::{sink, source, sink_string, source_string};

pub trait Op {
    fn apply(&self, x: i64) -> i64;
}

pub struct A0 { pub c: i64 }

impl Op for A0 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u0() {
    let o: &dyn Op = &A0 { c: 10 };
    sink(0, o.apply(source(0)));
}

pub struct A1 { pub c: i64 }

impl Op for A1 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u1() {
    let o: &dyn Op = &A1 { c: 11 };
    sink(1, o.apply(source(1)));
}

pub struct A2 { pub c: i64 }

impl Op for A2 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u2() {
    let o: &dyn Op = &A2 { c: 12 };
    sink(2, o.apply(source(2)));
}

pub struct A3 { pub c: i64 }

impl Op for A3 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u3() {
    let o: &dyn Op = &A3 { c: 13 };
    sink(3, o.apply(source(3)));
}

pub struct A4 { pub c: i64 }

impl Op for A4 {
    fn apply(&self, x: i64) -> i64 { x + self.c }
}

pub fn u4() {
    let o: &dyn Op = &A4 { c: 14 };
    sink(4, o.apply(source(4)));
}

pub trait S_Op {
    fn apply(&self, x: String) -> String;
}

pub struct S_A0 { pub c: String }

impl S_Op for S_A0 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u0() {
    let o: &dyn S_Op = &S_A0 { c: "10".to_string() };
    sink_string(0, &o.apply(source_string(0)));
}

pub struct S_A1 { pub c: String }

impl S_Op for S_A1 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u1() {
    let o: &dyn S_Op = &S_A1 { c: "11".to_string() };
    sink_string(1, &o.apply(source_string(1)));
}

pub struct S_A2 { pub c: String }

impl S_Op for S_A2 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u2() {
    let o: &dyn S_Op = &S_A2 { c: "12".to_string() };
    sink_string(2, &o.apply(source_string(2)));
}

pub struct S_A3 { pub c: String }

impl S_Op for S_A3 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u3() {
    let o: &dyn S_Op = &S_A3 { c: "13".to_string() };
    sink_string(3, &o.apply(source_string(3)));
}

pub struct S_A4 { pub c: String }

impl S_Op for S_A4 {
    fn apply(&self, x: String) -> String { format!("{}{}", x, self.c) }
}

pub fn s_u4() {
    let o: &dyn S_Op = &S_A4 { c: "14".to_string() };
    sink_string(4, &o.apply(source_string(4)));
}
