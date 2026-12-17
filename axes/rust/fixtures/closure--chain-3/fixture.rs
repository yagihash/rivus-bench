use crate::rt::{p, sink, sink_string, source, source_string};

// closure--chain-3: for each type a flow function and its control, which differs from it in one line.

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
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:33:30 closure");
        g2();
        f2()
    }));
    sink((s.f.take().unwrap())());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:41:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:47:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:52:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:58:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:65:30 closure");
        g2();
        f2()
    }));
    sink((s.f.take().unwrap())());
}

struct FinString {
    f: Option<Box<dyn FnOnce() -> String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:77:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:83:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:88:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:94:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:101:30 closure");
        g2();
        f2()
    }));
    sink_string((s.f.take().unwrap())());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:109:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:115:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:120:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:126:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:133:30 closure");
        g2();
        f2()
    }));
    sink_string((s.f.take().unwrap())());
}
