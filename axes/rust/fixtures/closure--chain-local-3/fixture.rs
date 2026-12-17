use crate::rt::{p, sink, sink_string, source, source_string};

// closure--chain-local-3: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut fin: Box<dyn Fn() -> i64> = Box::new(move || {
        let _a = p("fixture.rs:10:55 closure");
        v.clone()
    });
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:14:65 closure");
        u.clone()
    });
    let f1 = fin;
    let g1 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:20:25 closure");
        g1();
        f1()
    });
    let f2 = fin;
    let g2 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:27:25 closure");
        g2();
        f2()
    });
    sink(fin());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut fin: Box<dyn Fn() -> i64> = Box::new(move || {
        let _a = p("fixture.rs:40:55 closure");
        k.clone()
    });
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:44:65 closure");
        u.clone()
    });
    let f1 = fin;
    let g1 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:50:25 closure");
        g1();
        f1()
    });
    let f2 = fin;
    let g2 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:57:25 closure");
        g2();
        f2()
    });
    sink(fin());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut fin: Box<dyn Fn() -> String> = Box::new(move || {
        let _a = p("fixture.rs:70:58 closure");
        v.clone()
    });
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:74:68 closure");
        u.clone()
    });
    let f1 = fin;
    let g1 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:80:25 closure");
        g1();
        f1()
    });
    let f2 = fin;
    let g2 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:87:25 closure");
        g2();
        f2()
    });
    sink_string(fin());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:95:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut fin: Box<dyn Fn() -> String> = Box::new(move || {
        let _a = p("fixture.rs:100:58 closure");
        k.clone()
    });
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:104:68 closure");
        u.clone()
    });
    let f1 = fin;
    let g1 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:110:25 closure");
        g1();
        f1()
    });
    let f2 = fin;
    let g2 = g.clone();
    fin = Box::new(move || {
        let _a = p("fixture.rs:117:25 closure");
        g2();
        f2()
    });
    sink_string(fin());
}
