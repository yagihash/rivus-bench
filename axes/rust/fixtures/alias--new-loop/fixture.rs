use crate::rt::{p, sink, sink_string, source, source_string};

// alias--new-loop: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    val: i64,
}

fn fill_int(xs: &mut Vec<std::rc::Rc<std::cell::RefCell<ObjInt>>>, ys: &mut Vec<std::rc::Rc<std::cell::RefCell<ObjInt>>>) {
    let _a = p("fixture.rs:9:4 fill_int");
    for _ in 0..2 {
        let o = std::rc::Rc::new(std::cell::RefCell::new(ObjInt { val: 20 }));
        xs.push(o.clone());
        ys.push(o);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut xs = Vec::new();
    let mut ys = Vec::new();
    fill_int(&mut xs, &mut ys);
    xs[0].borrow_mut().val = source();
    sink(ys[0].borrow().val.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let mut xs = Vec::new();
    let mut ys = Vec::new();
    fill_int(&mut xs, &mut ys);
    xs[0].borrow_mut().val = source();
    sink(ys[1].borrow().val.clone());
}

struct ObjString {
    val: String,
}

fn fill_string(xs: &mut Vec<std::rc::Rc<std::cell::RefCell<ObjString>>>, ys: &mut Vec<std::rc::Rc<std::cell::RefCell<ObjString>>>) {
    let _a = p("fixture.rs:40:4 fill_string");
    for _ in 0..2 {
        let o = std::rc::Rc::new(std::cell::RefCell::new(ObjString { val: "c20".to_string() }));
        xs.push(o.clone());
        ys.push(o);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let mut xs = Vec::new();
    let mut ys = Vec::new();
    fill_string(&mut xs, &mut ys);
    xs[0].borrow_mut().val = source_string();
    sink_string(ys[0].borrow().val.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:58:15 ctrl_string");
    let mut xs = Vec::new();
    let mut ys = Vec::new();
    fill_string(&mut xs, &mut ys);
    xs[0].borrow_mut().val = source_string();
    sink_string(ys[1].borrow().val.clone());
}
