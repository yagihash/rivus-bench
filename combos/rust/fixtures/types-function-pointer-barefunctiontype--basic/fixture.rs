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

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:1451:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1457:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1469:8 CtxBoundImplE::run");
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
                let _a = p("fixture.rs:1480:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1485:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1492:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1496:12 fl_dec");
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

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:1512:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1518:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1530:8 CtxImplArgImplE::run");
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
                let _a = p("fixture.rs:1541:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1546:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1553:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1557:12 fl_dec");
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

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:1573:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1580:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1592:8 CtxMakeImplE::run");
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
                let _a = p("fixture.rs:1603:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1608:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1615:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1619:12 fl_dec");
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

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:1635:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1641:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1653:8 CtxDynImplE::run");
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
                let _a = p("fixture.rs:1664:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1669:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1676:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1680:12 fl_dec");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1696:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1702:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1714:8 CtxBoundImplC::run");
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
                let _a = p("fixture.rs:1725:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1730:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1737:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1741:12 fl_dec");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1757:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1763:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1775:8 CtxImplArgImplC::run");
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
                let _a = p("fixture.rs:1786:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1791:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1798:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1802:12 fl_dec");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1818:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1825:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1837:8 CtxMakeImplC::run");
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
                let _a = p("fixture.rs:1848:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1853:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1860:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1864:12 fl_dec");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1880:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1886:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1898:8 CtxDynImplC::run");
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
                let _a = p("fixture.rs:1909:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1914:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1921:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1925:12 fl_dec");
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

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:1941:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1947:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1959:8 CtxBoundImplSE::run");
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
                let _a = p("fixture.rs:1970:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1975:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1982:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1986:12 fl_dec");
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

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:2002:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:2008:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2020:8 CtxImplArgImplSE::run");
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
                let _a = p("fixture.rs:2031:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2036:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2043:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2047:12 fl_dec");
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

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:2063:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2070:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2082:8 CtxMakeImplSE::run");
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
                let _a = p("fixture.rs:2093:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2098:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2105:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2109:12 fl_dec");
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

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:2125:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2131:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2143:8 CtxDynImplSE::run");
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
                let _a = p("fixture.rs:2154:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2159:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2166:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2170:12 fl_dec");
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

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2186:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2192:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2204:8 CtxBoundImplSC::run");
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
                let _a = p("fixture.rs:2215:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2220:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2227:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2231:12 fl_dec");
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

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2247:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2253:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2265:8 CtxImplArgImplSC::run");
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
                let _a = p("fixture.rs:2276:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2281:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2288:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2292:12 fl_dec");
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

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2308:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2315:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2327:8 CtxMakeImplSC::run");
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
                let _a = p("fixture.rs:2338:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2343:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2350:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2354:12 fl_dec");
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

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2370:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2376:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2388:8 CtxDynImplSC::run");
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
                let _a = p("fixture.rs:2399:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:2404:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2411:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:2415:12 fl_dec");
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
