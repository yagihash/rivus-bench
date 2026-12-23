use crate::*;

pub fn wrap10(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap9(Box::new(move || f()))
}

pub fn s_wrap10(f: Box<dyn Fn() -> String>) -> String {
    s_wrap9(Box::new(move || f()))
}

pub fn wrap11(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap10(Box::new(move || f()))
}

pub fn s_wrap11(f: Box<dyn Fn() -> String>) -> String {
    s_wrap10(Box::new(move || f()))
}

pub fn wrap12(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap11(Box::new(move || f()))
}

pub fn s_wrap12(f: Box<dyn Fn() -> String>) -> String {
    s_wrap11(Box::new(move || f()))
}
