use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("carrier.rs:14:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("carrier.rs:19:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:26:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:30:8 fl_dec");
        x.fl_down()
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:45:8 ctx_file_c");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("carrier.rs:56:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("carrier.rs:61:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:68:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:72:8 fl_dec");
        x.fl_down()
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let f: fn(i64) -> i64 = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:87:8 ctx_file_se");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("carrier.rs:98:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("carrier.rs:103:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:110:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:114:8 fl_dec");
        x.fl_down()
    }
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let f: fn(String) -> String = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:129:8 ctx_file_sc");
    trait FlStep {
        fn fl_up(self) -> Self;
        fn fl_down(self) -> Self;
    }
    impl FlStep for i64 {
        fn fl_up(self) -> i64 { self + 1 }
        fn fl_down(self) -> i64 { self - 1 }
    }
    impl FlStep for String {
        fn fl_up(mut self) -> String {
            let _a = p("carrier.rs:140:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("carrier.rs:145:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:152:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("carrier.rs:156:8 fl_dec");
        x.fl_down()
    }
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let f: fn(String) -> String = if crate::rt::d() {
        fl_inc
    } else {
        fl_dec
    };
    let r = f(a);
    sink_string(r);
}
