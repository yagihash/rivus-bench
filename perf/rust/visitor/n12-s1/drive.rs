use std::any::Any;
use std::rc::Rc;
use crate::bench::{sink, sink_string, source, source_string};
use crate::nodes::*;
use crate::u0000::*;
use crate::u0001::*;
use crate::u0002::*;

pub fn build0(vs: &mut Vec<Rc<dyn Visitor>>) {
    vs.push(Rc::new(V0::default()));
    vs.push(Rc::new(V1::default()));
    vs.push(Rc::new(V2::default()));
    vs.push(Rc::new(V3::default()));
    vs.push(Rc::new(V4::default()));
    vs.push(Rc::new(V5::default()));
    vs.push(Rc::new(V6::default()));
    vs.push(Rc::new(V7::default()));
    vs.push(Rc::new(V8::default()));
    vs.push(Rc::new(V9::default()));
    vs.push(Rc::new(V10::default()));
    vs.push(Rc::new(V11::default()));
}

pub fn link0(vs: &[Rc<dyn Visitor>]) {
    let v0: &dyn Any = vs[0].as_ref();
    *v0.downcast_ref::<V0>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[1]));
    let v1: &dyn Any = vs[1].as_ref();
    *v1.downcast_ref::<V1>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[2]));
    let v2: &dyn Any = vs[2].as_ref();
    *v2.downcast_ref::<V2>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[3]));
    let v3: &dyn Any = vs[3].as_ref();
    *v3.downcast_ref::<V3>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[4]));
    let v4: &dyn Any = vs[4].as_ref();
    *v4.downcast_ref::<V4>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[5]));
    let v5: &dyn Any = vs[5].as_ref();
    *v5.downcast_ref::<V5>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[6]));
    let v6: &dyn Any = vs[6].as_ref();
    *v6.downcast_ref::<V6>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[7]));
    let v7: &dyn Any = vs[7].as_ref();
    *v7.downcast_ref::<V7>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[8]));
    let v8: &dyn Any = vs[8].as_ref();
    *v8.downcast_ref::<V8>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[9]));
    let v9: &dyn Any = vs[9].as_ref();
    *v9.downcast_ref::<V9>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[10]));
    let v10: &dyn Any = vs[10].as_ref();
    *v10.downcast_ref::<V10>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[11]));
    let v11: &dyn Any = vs[11].as_ref();
    *v11.downcast_ref::<V11>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[0]));
}

pub fn drive() {
    let mut vs: Vec<Rc<dyn Visitor>> = Vec::new();
    build0(&mut vs);
    link0(&vs);
    let root = N0 { child: Box::new(N1 { child: Box::new(N2 { child: Box::new(N3 { child: Box::new(Leaf) }) }) }) };
    for v in &vs {
        root.accept(v.as_ref(), 1, -1);
    }
    let mut x = source(12);
    for i in 0..12_usize {
        x = root.accept(vs[i - i % 4].as_ref(), x, i as i64);
    }
    sink(12, x);
}

pub fn s_build0(vs: &mut Vec<Rc<dyn S_Visitor>>) {
    vs.push(Rc::new(S_V0::default()));
    vs.push(Rc::new(S_V1::default()));
    vs.push(Rc::new(S_V2::default()));
    vs.push(Rc::new(S_V3::default()));
    vs.push(Rc::new(S_V4::default()));
    vs.push(Rc::new(S_V5::default()));
    vs.push(Rc::new(S_V6::default()));
    vs.push(Rc::new(S_V7::default()));
    vs.push(Rc::new(S_V8::default()));
    vs.push(Rc::new(S_V9::default()));
    vs.push(Rc::new(S_V10::default()));
    vs.push(Rc::new(S_V11::default()));
}

pub fn s_link0(vs: &[Rc<dyn S_Visitor>]) {
    let v0: &dyn Any = vs[0].as_ref();
    *v0.downcast_ref::<S_V0>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[1]));
    let v1: &dyn Any = vs[1].as_ref();
    *v1.downcast_ref::<S_V1>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[2]));
    let v2: &dyn Any = vs[2].as_ref();
    *v2.downcast_ref::<S_V2>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[3]));
    let v3: &dyn Any = vs[3].as_ref();
    *v3.downcast_ref::<S_V3>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[4]));
    let v4: &dyn Any = vs[4].as_ref();
    *v4.downcast_ref::<S_V4>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[5]));
    let v5: &dyn Any = vs[5].as_ref();
    *v5.downcast_ref::<S_V5>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[6]));
    let v6: &dyn Any = vs[6].as_ref();
    *v6.downcast_ref::<S_V6>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[7]));
    let v7: &dyn Any = vs[7].as_ref();
    *v7.downcast_ref::<S_V7>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[8]));
    let v8: &dyn Any = vs[8].as_ref();
    *v8.downcast_ref::<S_V8>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[9]));
    let v9: &dyn Any = vs[9].as_ref();
    *v9.downcast_ref::<S_V9>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[10]));
    let v10: &dyn Any = vs[10].as_ref();
    *v10.downcast_ref::<S_V10>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[11]));
    let v11: &dyn Any = vs[11].as_ref();
    *v11.downcast_ref::<S_V11>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[0]));
}

pub fn s_drive() {
    let mut vs: Vec<Rc<dyn S_Visitor>> = Vec::new();
    s_build0(&mut vs);
    s_link0(&vs);
    let root = S_N0 { child: Box::new(S_N1 { child: Box::new(S_N2 { child: Box::new(S_N3 { child: Box::new(S_Leaf) }) }) }) };
    for v in &vs {
        root.accept(v.as_ref(), "a".to_string(), -1);
    }
    let mut x = source_string(12);
    for i in 0..12_usize {
        x = root.accept(vs[i - i % 4].as_ref(), x, i as i64);
    }
    sink_string(12, &x);
}
