use crate::*;

pub fn wrap0(f: Box<dyn Fn() -> i64>) -> i64 {
    f()
}

pub fn s_wrap0(f: Box<dyn Fn() -> String>) -> String {
    f()
}

pub fn wrap1(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap0(Box::new(move || f()))
}

pub fn s_wrap1(f: Box<dyn Fn() -> String>) -> String {
    s_wrap0(Box::new(move || f()))
}

pub fn wrap2(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap1(Box::new(move || f()))
}

pub fn s_wrap2(f: Box<dyn Fn() -> String>) -> String {
    s_wrap1(Box::new(move || f()))
}

pub fn wrap3(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap2(Box::new(move || f()))
}

pub fn s_wrap3(f: Box<dyn Fn() -> String>) -> String {
    s_wrap2(Box::new(move || f()))
}

pub fn wrap4(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap3(Box::new(move || f()))
}

pub fn s_wrap4(f: Box<dyn Fn() -> String>) -> String {
    s_wrap3(Box::new(move || f()))
}
