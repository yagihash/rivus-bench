use crate::bench::{sink, source, sink_string, source_string};
use crate::tablelib::*;

pub fn u0(cfg: &Config) {
    let c = T0Create::new(cfg)
        .set_f0(source(0))
        .set_f1(source(3))
        .set_f2(1)
        .set_f3(1)
        .save();
    sink(0, c.f0);
    T0Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T0Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u0(cfg: &SConfig) {
    let c = ST0Create::new(cfg)
        .set_f0(source_string(0))
        .set_f1(source_string(3))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    sink_string(0, &c.f0);
    ST0Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST0Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u1(cfg: &Config) {
    T1Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    let u = T1Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(source(1))
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    sink(1, u.f0);
    T1Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u1(cfg: &SConfig) {
    ST1Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    let u = ST1Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(source_string(1))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    sink_string(1, &u.f0);
    ST1Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u2(cfg: &Config) {
    T2Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T2Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    let r = T2Query::new(cfg)
        .where_(eq("f0", Value::Int(source(2))))
        .where_(eq("f0", Value::Int(1)))
        .first();
    sink(2, r.f0);
}

pub fn s_u2(cfg: &SConfig) {
    ST2Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST2Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    let r = ST2Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(source_string(2))))
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
    sink_string(2, &r.f0);
}

pub fn u3(cfg: &Config) {
    T3Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T3Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T3Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u3(cfg: &SConfig) {
    ST3Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST3Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST3Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}

pub fn u4(cfg: &Config) {
    T4Create::new(cfg)
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T4Update::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .set_f0(1)
        .set_f1(1)
        .set_f2(1)
        .set_f3(1)
        .save();
    T4Query::new(cfg)
        .where_(eq("f0", Value::Int(1)))
        .first();
}

pub fn s_u4(cfg: &SConfig) {
    ST4Create::new(cfg)
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST4Update::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .set_f0(String::from("a"))
        .set_f1(String::from("a"))
        .set_f2(String::from("a"))
        .set_f3(String::from("a"))
        .save();
    ST4Query::new(cfg)
        .where_(s_eq("f0", SValue::Str(String::from("a"))))
        .first();
}
