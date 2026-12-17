use crate::rt::{p, sink, sink_string, source, source_string};

// closure--chain-2: for each type a flow function and its control, which differs from it in one line.

struct FinInt {
    f: Option<Box<dyn FnOnce() -> i64>>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:9:15 flow_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:15:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:20:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:26:30 closure");
        g1();
        f1()
    }));
    sink((s.f.take().unwrap())());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:40:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:45:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:51:30 closure");
        g1();
        f1()
    }));
    sink((s.f.take().unwrap())());
}

struct FinString {
    f: Option<Box<dyn FnOnce() -> String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:69:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:74:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:80:30 closure");
        g1();
        f1()
    }));
    sink_string((s.f.take().unwrap())());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:88:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:94:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:99:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:105:30 closure");
        g1();
        f1()
    }));
    sink_string((s.f.take().unwrap())());
}
