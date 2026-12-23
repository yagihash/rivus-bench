use crate::u0000::f4;
use crate::u0000::s_f4;

pub fn f5(s: i64) -> i64 {
    f4(f4(s))
}

pub fn s_f5(s: String) -> String {
    s_f4(s_f4(s))
}

pub fn f6(s: i64) -> i64 {
    f5(f5(s))
}

pub fn s_f6(s: String) -> String {
    s_f5(s_f5(s))
}

pub fn f7(s: i64) -> i64 {
    f6(f6(s))
}

pub fn s_f7(s: String) -> String {
    s_f6(s_f6(s))
}

pub fn f8(s: i64) -> i64 {
    f7(f7(s))
}

pub fn s_f8(s: String) -> String {
    s_f7(s_f7(s))
}

pub fn f9(s: i64) -> i64 {
    f8(f8(s))
}

pub fn s_f9(s: String) -> String {
    s_f8(s_f8(s))
}
