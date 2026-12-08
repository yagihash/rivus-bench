use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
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
            let _a = p("fixture.rs:26:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:31:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:38:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:42:8 fl_dec");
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

pub fn flow_arg_call() {
    let _a = p("fixture.rs:57:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:63:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:69:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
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
            let _a = p("fixture.rs:81:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:86:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:93:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:97:8 fl_dec");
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

pub fn flow_arg_file() {
    let _a = p("fixture.rs:112:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:118:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:124:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:127:18 closure");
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
                let _a = p("fixture.rs:138:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:143:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:150:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:154:12 fl_dec");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:178:8 CtxImplE::run");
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
                let _a = p("fixture.rs:189:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:194:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:201:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:205:12 fl_dec");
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
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:221:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:232:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:247:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:252:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:259:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:263:8 fl_dec");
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

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:278:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
            let _a = p("fixture.rs:292:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:297:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:304:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:308:8 fl_dec");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:323:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:328:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:343:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:348:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:355:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:359:8 fl_dec");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:374:8 ctx_call_c");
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
            let _a = p("fixture.rs:385:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:390:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:397:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:401:8 fl_dec");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:416:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:422:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:428:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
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
            let _a = p("fixture.rs:440:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:445:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:452:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:456:8 fl_dec");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:471:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:477:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:483:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:486:18 closure");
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
                let _a = p("fixture.rs:497:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:502:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:509:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:513:12 fl_dec");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:537:8 CtxImplC::run");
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
                let _a = p("fixture.rs:548:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:553:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:560:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:564:12 fl_dec");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:580:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:591:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:606:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:611:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:618:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:622:8 fl_dec");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:637:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
            let _a = p("fixture.rs:651:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:656:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:663:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:667:8 fl_dec");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:682:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:687:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:702:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:707:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:714:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:718:8 fl_dec");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:733:8 ctx_call_se");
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
            let _a = p("fixture.rs:744:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:749:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:756:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:760:8 fl_dec");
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

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:775:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:781:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:787:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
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
            let _a = p("fixture.rs:799:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:804:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:811:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:815:8 fl_dec");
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

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:830:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:836:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:842:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:845:18 closure");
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
                let _a = p("fixture.rs:856:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:861:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:868:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:872:12 fl_dec");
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
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:896:8 CtxImplSE::run");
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
                let _a = p("fixture.rs:907:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:912:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:919:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:923:12 fl_dec");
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
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:939:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:950:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:965:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:970:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:977:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:981:8 fl_dec");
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

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:996:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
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
            let _a = p("fixture.rs:1010:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1015:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1022:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1026:8 fl_dec");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1041:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:1046:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:1061:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1066:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1073:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1077:8 fl_dec");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1092:8 ctx_call_sc");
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
            let _a = p("fixture.rs:1103:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1108:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1115:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1119:8 fl_dec");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1134:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1140:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1146:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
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
            let _a = p("fixture.rs:1158:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1163:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1170:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1174:8 fl_dec");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1189:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1195:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1201:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1204:18 closure");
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
                let _a = p("fixture.rs:1215:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1220:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1227:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1231:12 fl_dec");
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
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1255:8 CtxImplSC::run");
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
                let _a = p("fixture.rs:1266:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1271:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1278:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1282:12 fl_dec");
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
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1298:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1309:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:1324:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1329:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1336:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1340:8 fl_dec");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1355:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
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
            let _a = p("fixture.rs:1369:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1374:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1381:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1385:8 fl_dec");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1400:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1405:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:1420:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:1425:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1432:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:1436:8 fl_dec");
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
