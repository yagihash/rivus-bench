use crate::bench::{sink, source, sink_string, source_string};
use crate::tablelib::*;

pub fn u5(cfg: &Config) {
    T5Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T5Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T5Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u5(cfg: &SConfig) {
    ST5Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST5Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST5Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u6(cfg: &Config) {
    T6Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T6Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T6Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u6(cfg: &SConfig) {
    ST6Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST6Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST6Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u7(cfg: &Config) {
    T7Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T7Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T7Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u7(cfg: &SConfig) {
    ST7Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST7Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST7Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u8(cfg: &Config) {
    T8Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T8Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T8Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u8(cfg: &SConfig) {
    ST8Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST8Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST8Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u9(cfg: &Config) {
    T9Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T9Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T9Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u9(cfg: &SConfig) {
    ST9Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST9Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST9Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}
