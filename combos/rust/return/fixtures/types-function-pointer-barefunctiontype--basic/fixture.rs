use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:57:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:64:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:71:8 ctx_gen_e");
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
            let _a = p("fixture.rs:83:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:88:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:95:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:99:8 fl_dec");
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
    r
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:114:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:121:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:128:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:131:18 closure");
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
                let _a = p("fixture.rs:142:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:147:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:154:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:158:12 fl_dec");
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
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:183:8 CtxImplE::run");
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
                let _a = p("fixture.rs:194:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:199:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:206:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:210:12 fl_dec");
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
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:226:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:239:8 CtxBoxE::run");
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
                let _a = p("fixture.rs:250:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:255:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:262:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:266:12 fl_dec");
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
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:282:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:291:8 ctx_elem_e");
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
            let _a = p("fixture.rs:302:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:307:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:314:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:318:8 fl_dec");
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
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:333:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:341:8 ctx_out_e");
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
            let _a = p("fixture.rs:352:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:357:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:364:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:368:8 fl_dec");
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
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:383:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:392:8 ctx_call_c");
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
            let _a = p("fixture.rs:403:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:408:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:415:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:419:8 fl_dec");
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
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:434:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:441:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:448:8 ctx_gen_c");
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
            let _a = p("fixture.rs:460:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:465:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:472:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:476:8 fl_dec");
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
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:491:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:498:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:505:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:508:18 closure");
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
                let _a = p("fixture.rs:519:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:524:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:531:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:535:12 fl_dec");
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
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:560:8 CtxImplC::run");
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
                let _a = p("fixture.rs:571:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:576:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:583:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:587:12 fl_dec");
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
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:603:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:616:8 CtxBoxC::run");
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
                let _a = p("fixture.rs:627:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:632:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:639:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:643:12 fl_dec");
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
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:659:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:668:8 ctx_elem_c");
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
            let _a = p("fixture.rs:679:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:684:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:691:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:695:8 fl_dec");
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
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:710:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:718:8 ctx_out_c");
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
            let _a = p("fixture.rs:729:12 FlStep::fl_up");
            self.push('1');
            self
        }
        fn fl_down(mut self) -> String {
            let _a = p("fixture.rs:734:12 FlStep::fl_down");
            self.push('2');
            self
        }
    }
    
    fn fl_inc<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:741:8 fl_inc");
        x.fl_up()
    }
    fn fl_dec<T: FlStep>(x: T) -> T {
        let _a = p("fixture.rs:745:8 fl_dec");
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
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:760:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:769:8 flow_arg_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:776:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:788:8 CtxBoundImplE::run");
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
                let _a = p("fixture.rs:799:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:804:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:811:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:815:12 fl_dec");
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
        r
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:831:8 flow_arg_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:838:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:850:8 CtxImplArgImplE::run");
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
                let _a = p("fixture.rs:861:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:866:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:873:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:877:12 fl_dec");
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
        r
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:893:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:901:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:913:8 CtxMakeImplE::run");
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
                let _a = p("fixture.rs:924:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:929:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:936:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:940:12 fl_dec");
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
        r
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:956:8 flow_arg_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:963:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:975:8 CtxDynImplE::run");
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
                let _a = p("fixture.rs:986:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:991:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:998:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1002:12 fl_dec");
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
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1018:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1025:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1037:8 CtxBoundImplC::run");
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
                let _a = p("fixture.rs:1048:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1053:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1060:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1064:12 fl_dec");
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
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1080:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1087:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1099:8 CtxImplArgImplC::run");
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
                let _a = p("fixture.rs:1110:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1115:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1122:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1126:12 fl_dec");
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
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1142:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1150:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1162:8 CtxMakeImplC::run");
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
                let _a = p("fixture.rs:1173:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1178:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1185:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1189:12 fl_dec");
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
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1205:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1212:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1224:8 CtxDynImplC::run");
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
                let _a = p("fixture.rs:1235:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:1240:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1247:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:1251:12 fl_dec");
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
        r
    }
}
