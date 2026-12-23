use crate::*;

pub fn wrap5(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap4(Box::new(move || f()))
}

pub fn s_wrap5(f: Box<dyn Fn() -> String>) -> String {
    s_wrap4(Box::new(move || f()))
}

pub fn wrap6(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap5(Box::new(move || f()))
}

pub fn s_wrap6(f: Box<dyn Fn() -> String>) -> String {
    s_wrap5(Box::new(move || f()))
}

pub fn wrap7(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap6(Box::new(move || f()))
}

pub fn s_wrap7(f: Box<dyn Fn() -> String>) -> String {
    s_wrap6(Box::new(move || f()))
}

pub fn wrap8(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap7(Box::new(move || f()))
}

pub fn s_wrap8(f: Box<dyn Fn() -> String>) -> String {
    s_wrap7(Box::new(move || f()))
}

pub fn wrap9(f: Box<dyn Fn() -> i64>) -> i64 {
    wrap8(Box::new(move || f()))
}

pub fn s_wrap9(f: Box<dyn Fn() -> String>) -> String {
    s_wrap8(Box::new(move || f()))
}
