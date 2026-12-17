use crate::rt::{p, sink, sink_string, source, source_string};

// closure--chain-fn-3: for each type a flow function and its control, which differs from it in one line.

struct FinInt {
    f: Box<dyn Fn() -> i64>,
}

fn chain_int(s: &mut FinInt, g: std::rc::Rc<dyn Fn() -> i64>) {
    let _a = p("fixture.rs:9:4 chain_int");
    let f = std::mem::replace(&mut s.f, Box::new(|| {
        let _a = p("fixture.rs:11:50 closure");
        unreachable!()
    }));
    s.f = Box::new(move || {
        let _a = p("fixture.rs:15:25 closure");
        g();
        f()
    });
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:22:15 flow_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Box::new(move || {
            let _a = p("fixture.rs:28:26 closure");
            v.clone()
        }),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:33:65 closure");
        u.clone()
    });
    chain_int(&mut s, g.clone());
    chain_int(&mut s, g.clone());
    sink((s.f)());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:42:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Box::new(move || {
            let _a = p("fixture.rs:48:26 closure");
            k.clone()
        }),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:53:65 closure");
        u.clone()
    });
    chain_int(&mut s, g.clone());
    chain_int(&mut s, g.clone());
    sink((s.f)());
}

struct FinString {
    f: Box<dyn Fn() -> String>,
}

fn chain_string(s: &mut FinString, g: std::rc::Rc<dyn Fn() -> String>) {
    let _a = p("fixture.rs:66:4 chain_string");
    let f = std::mem::replace(&mut s.f, Box::new(|| {
        let _a = p("fixture.rs:68:50 closure");
        unreachable!()
    }));
    s.f = Box::new(move || {
        let _a = p("fixture.rs:72:25 closure");
        g();
        f()
    });
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:79:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Box::new(move || {
            let _a = p("fixture.rs:85:26 closure");
            v.clone()
        }),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:90:68 closure");
        u.clone()
    });
    chain_string(&mut s, g.clone());
    chain_string(&mut s, g.clone());
    sink_string((s.f)());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:99:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Box::new(move || {
            let _a = p("fixture.rs:105:26 closure");
            k.clone()
        }),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:110:68 closure");
        u.clone()
    });
    chain_string(&mut s, g.clone());
    chain_string(&mut s, g.clone());
    sink_string((s.f)());
}
