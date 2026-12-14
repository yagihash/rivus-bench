use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:7:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:13:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("carrier.rs:24:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("carrier.rs:32:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_b();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:44:8 ctx_file_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:48:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:54:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("carrier.rs:65:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("carrier.rs:73:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_b();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:85:8 ctx_file_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:89:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:95:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("carrier.rs:106:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("carrier.rs:114:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: ctx_src };
    let u: String = "c20".to_string();
    let r = c.fl_b();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:126:8 ctx_file_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:130:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:136:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    
    trait FlSup<T> {
        fn fl_a(&self) -> T;
    }
    trait FlSub<T: FlBump>: FlSup<T> {
        fn fl_b(&self) -> T {
            let _a = p("carrier.rs:147:12 FlSub::fl_b");
            let v = self.fl_a();
            v.fl_bump()
        }
    }
    struct FlCell<T> { v: T }
    impl<T: Clone> FlSup<T> for FlCell<T> {
        fn fl_a(&self) -> T {
            let _a = p("carrier.rs:155:12 FlCell::fl_a");
            self.v.clone()
        }
    }
    impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
    let c = FlCell { v: "c10".to_string() };
    let u: String = ctx_src;
    let r = c.fl_b();
    sink_string(r);
}
