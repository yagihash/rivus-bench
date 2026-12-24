use crate::bench::{sink, source, sink_string, source_string};
use crate::tablelib::*;

pub fn u10(cfg: &Config) {
    T10Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T10Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T10Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u10(cfg: &SConfig) {
    ST10Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST10Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST10Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u11(cfg: &Config) {
    T11Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T11Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T11Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u11(cfg: &SConfig) {
    ST11Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST11Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST11Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}
