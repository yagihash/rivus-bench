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
    let fin = s.f.take().unwrap();
    sink(fin());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:42:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:48:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:53:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:59:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:66:30 closure");
        g2();
        f2()
    }));
    let fin = s.f.take().unwrap();
    sink(fin());
}

struct FinString {
    f: Option<Box<dyn FnOnce() -> String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:79:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:85:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:90:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:96:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:103:30 closure");
        g2();
        f2()
    }));
    let fin = s.f.take().unwrap();
    sink_string(fin());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:112:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:118:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:123:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:129:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:136:30 closure");
        g2();
        f2()
    }));
    let fin = s.f.take().unwrap();
    sink_string(fin());
}
