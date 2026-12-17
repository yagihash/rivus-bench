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
    let fin = s.f.take().unwrap();
    sink(fin());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:56:15 ctrl_int");
    let v = source();
    let k = 20;
    let u = 30;
    let mut s = FinInt {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:62:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> i64> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:67:65 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:73:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:80:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:87:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:94:30 closure");
        g4();
        f4()
    }));
    let fin = s.f.take().unwrap();
    sink(fin());
}

struct FinString {
    f: Option<Box<dyn FnOnce() -> String>>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:107:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:113:31 closure");
            v.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:118:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:124:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:131:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:138:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:145:30 closure");
        g4();
        f4()
    }));
    let fin = s.f.take().unwrap();
    sink_string(fin());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:154:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let u = "c30".to_string();
    let mut s = FinString {
        f: Some(Box::new(move || {
            let _a = p("fixture.rs:160:31 closure");
            k.clone()
        })),
    };
    let g: std::rc::Rc<dyn Fn() -> String> = std::rc::Rc::new(move || {
        let _a = p("fixture.rs:165:68 closure");
        u.clone()
    });
    let f1 = s.f.take().unwrap();
    let g1 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:171:30 closure");
        g1();
        f1()
    }));
    let f2 = s.f.take().unwrap();
    let g2 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:178:30 closure");
        g2();
        f2()
    }));
    let f3 = s.f.take().unwrap();
    let g3 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:185:30 closure");
        g3();
        f3()
    }));
    let f4 = s.f.take().unwrap();
    let g4 = g.clone();
    s.f = Some(Box::new(move || {
        let _a = p("fixture.rs:192:30 closure");
        g4();
        f4()
    }));
    let fin = s.f.take().unwrap();
    sink_string(fin());
}
