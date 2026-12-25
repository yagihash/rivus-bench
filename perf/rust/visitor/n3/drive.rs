use std::rc::Rc;
use crate::bench::{sink, sink_string, source, source_string};
use crate::nodes::*;
use crate::u0000::*;

pub fn build0(vs: &mut Vec<Rc<dyn Visitor>>) {
    vs.push(Rc::new(V0::default()));
    vs.push(Rc::new(V1::default()));
    vs.push(Rc::new(V2::default()));
}

pub fn drive() {
    let mut vs: Vec<Rc<dyn Visitor>> = Vec::new();
    build0(&mut vs);
    let root = N0 { child: Box::new(N1 { child: Box::new(N2 { child: Box::new(N3 { child: Box::new(Leaf) }) }) }) };
    let mut x = source(3);
    for v in &vs {
        x = root.accept(v.as_ref(), x);
    }
    sink(3, x);
}

pub fn s_build0(vs: &mut Vec<Rc<dyn S_Visitor>>) {
    vs.push(Rc::new(S_V0::default()));
    vs.push(Rc::new(S_V1::default()));
    vs.push(Rc::new(S_V2::default()));
}

pub fn s_drive() {
    let mut vs: Vec<Rc<dyn S_Visitor>> = Vec::new();
    s_build0(&mut vs);
    let root = S_N0 { child: Box::new(S_N1 { child: Box::new(S_N2 { child: Box::new(S_N3 { child: Box::new(S_Leaf) }) }) }) };
    let mut x = source_string(3);
    for v in &vs {
        x = root.accept(v.as_ref(), x);
    }
    sink_string(3, &x);
}
