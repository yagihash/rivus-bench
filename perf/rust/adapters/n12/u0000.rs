use crate::bench::{sink, source, sink_string, source_string};
use crate::adapterlib::*;

pub fn logged(v: i64) {
    sink(1, v);
}

pub fn build(tag: i64) -> Box<dyn Driver> {
    let other = source(2);
    let mut d: Box<dyn Driver> = Box::new(Real { f0: source(0), f1: other, f2: other, f3: other });
    d = Box::new(Wrap0 { next: d, log: Box::new(|v| logged(v)), f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap1 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap2 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap3 { next: d, log: Box::new(|v| logged(v)), f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap4 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap5 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap6 { next: d, log: Box::new(|v| logged(v)), f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap7 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap8 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap9 { next: d, log: Box::new(|v| logged(v)), f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d = Box::new(Wrap10 { next: d, f0: tag, f1: other, f2: other, f3: other, seen: 0 });
    d
}

pub fn u0() {
    build(source(1)).transact(&mut |v| sink(0, v));
}

pub fn s_logged(v: String) {
    sink_string(1, &v);
}

pub fn s_build(tag: String) -> Box<dyn SDriver> {
    let other = source_string(2);
    let mut d: Box<dyn SDriver> = Box::new(SReal { f0: source_string(0), f1: other.clone(), f2: other.clone(), f3: other.clone() });
    d = Box::new(SWrap0 { next: d, log: Box::new(|v| s_logged(v)), f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap1 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap2 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap3 { next: d, log: Box::new(|v| s_logged(v)), f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap4 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap5 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap6 { next: d, log: Box::new(|v| s_logged(v)), f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap7 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap8 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap9 { next: d, log: Box::new(|v| s_logged(v)), f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d = Box::new(SWrap10 { next: d, f0: tag.clone(), f1: other.clone(), f2: other.clone(), f3: other.clone(), seen: String::new() });
    d
}

pub fn s_u0() {
    s_build(source_string(1)).transact(&mut |v| sink_string(0, &v));
}
