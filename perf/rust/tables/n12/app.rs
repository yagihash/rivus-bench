use std::any::Any;
use std::rc::Rc;
use crate::tablelib::*;

pub struct AppDriver;

impl Driver for AppDriver {
    fn store(&self, _column: &str, v: Value) -> Value {
        v
    }

    fn join(&self, _table: &str) {}

    fn first(&self, s: &Selector) -> Value {
        s.args[0].clone()
    }
}

pub fn hook0(next: Box<dyn Mutator>) -> Box<dyn Mutator> {
    Box::new(move |m: &mut dyn Mutation| -> Box<dyn Any> { next.mutate(m) })
}

pub fn hook1(next: Box<dyn Mutator>) -> Box<dyn Mutator> {
    Box::new(move |m: &mut dyn Mutation| -> Box<dyn Any> { next.mutate(m) })
}

pub fn intercept(next: Box<dyn Querier>) -> Box<dyn Querier> {
    Box::new(move |s: &mut Spec| -> Box<dyn Any> { next.query(s) })
}

pub fn new_config() -> Config {
    let hooks: Vec<Hook> = vec![
        Box::new(hook0),
        Box::new(hook1),
    ];
    Config { driver: Rc::new(AppDriver), hooks, inters: vec![Box::new(intercept)] }
}

pub struct SAppDriver;

impl SDriver for SAppDriver {
    fn store(&self, _column: &str, v: SValue) -> SValue {
        v
    }

    fn join(&self, _table: &str) {}

    fn first(&self, s: &SSelector) -> SValue {
        s.args[0].clone()
    }
}

pub fn s_hook0(next: Box<dyn SMutator>) -> Box<dyn SMutator> {
    Box::new(move |m: &mut dyn SMutation| -> Box<dyn Any> { next.mutate(m) })
}

pub fn s_hook1(next: Box<dyn SMutator>) -> Box<dyn SMutator> {
    Box::new(move |m: &mut dyn SMutation| -> Box<dyn Any> { next.mutate(m) })
}

pub fn s_intercept(next: Box<dyn SQuerier>) -> Box<dyn SQuerier> {
    Box::new(move |s: &mut SSpec| -> Box<dyn Any> { next.query(s) })
}

pub fn s_new_config() -> SConfig {
    let hooks: Vec<SHook> = vec![
        Box::new(s_hook0),
        Box::new(s_hook1),
    ];
    SConfig { driver: Rc::new(SAppDriver), hooks, inters: vec![Box::new(s_intercept)] }
}
