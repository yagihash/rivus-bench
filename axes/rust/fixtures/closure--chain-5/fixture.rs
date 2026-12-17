use crate::rt::{p, sink, sink_string, source, source_string};

// closure--chain-5: for each type a flow function and its control, which differs from it in one line.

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
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:40:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:47:30 closure");
        g4();
        f4()
    }));
    sink((s.f.take().unwrap())());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:55:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:61:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:66:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:72:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:79:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:86:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:93:30 closure");
        g4();
        f4()
    }));
    sink((s.f.take().unwrap())());
}

struct FinString {
    f: Option<Box<dyn FnOnce() -> String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:105:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:111:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:116:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:122:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:129:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:136:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:143:30 closure");
        g4();
        f4()
    }));
    sink_string((s.f.take().unwrap())());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:151:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:157:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:162:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:168:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:175:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:182:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:189:30 closure");
        g4();
        f4()
    }));
    sink_string((s.f.take().unwrap())());
}
