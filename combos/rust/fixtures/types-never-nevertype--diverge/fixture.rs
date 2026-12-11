use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:17:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:23:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_call() {
    let _a = p("fixture.rs:34:8 flow_unwind_drop_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_unwind_drop_generic() {
    let _a = p("fixture.rs:40:8 flow_unwind_drop_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:49:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:55:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_file() {
    let _a = p("fixture.rs:66:8 flow_unwind_drop_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_unwind_drop_pkg() {
    let _a = p("fixture.rs:72:8 flow_unwind_drop_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_unwind_drop_closure() {
    let _a = p("fixture.rs:78:8 flow_unwind_drop_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:81:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:83:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:89:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:109:8 CtxImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:111:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:117:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_iface() {
    let _a = p("fixture.rs:129:8 flow_unwind_drop_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_unwind_drop_field() {
    let _a = p("fixture.rs:140:8 flow_unwind_drop_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:146:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:152:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_elem() {
    let _a = p("fixture.rs:163:8 flow_unwind_drop_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:168:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:174:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:185:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_unwind_drop_ref() {
    let _a = p("fixture.rs:190:8 flow_unwind_drop_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:196:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:202:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = 20;
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:213:8 ctx_call_c");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:215:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:221:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:232:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:238:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:244:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:247:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:253:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:264:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:270:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:281:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:287:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:307:8 CtxImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:309:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:315:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:327:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:338:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:344:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:350:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:361:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:366:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:372:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:388:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:394:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: i64 }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:400:12 drop");
            let v = self.v.clone();
            sink(v);
        }
    }
    let u: i64 = ctx_src;
    let x = FlD { v: 10 };
    fl_diverge();
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:411:8 ctx_call_si");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:413:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:419:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_call() {
    let _a = p("fixture.rs:430:8 flow_unwind_drop_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_unwind_drop_string_generic() {
    let _a = p("fixture.rs:436:8 flow_unwind_drop_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:442:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:445:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:451:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_file() {
    let _a = p("fixture.rs:462:8 flow_unwind_drop_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_unwind_drop_string_pkg() {
    let _a = p("fixture.rs:468:8 flow_unwind_drop_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_unwind_drop_string_closure() {
    let _a = p("fixture.rs:474:8 flow_unwind_drop_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:477:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:479:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:485:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:505:8 CtxImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:507:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:513:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_iface() {
    let _a = p("fixture.rs:525:8 flow_unwind_drop_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_unwind_drop_string_field() {
    let _a = p("fixture.rs:536:8 flow_unwind_drop_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:542:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:548:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn flow_unwind_drop_string_elem() {
    let _a = p("fixture.rs:559:8 flow_unwind_drop_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:564:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:570:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:581:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_unwind_drop_string_ref() {
    let _a = p("fixture.rs:586:8 flow_unwind_drop_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:592:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:598:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = "c20".to_string();
    let x = FlD { v: ctx_src };
    fl_diverge();
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:609:8 ctx_call_sc");
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:611:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:617:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:628:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:634:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:640:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:643:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:649:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:660:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:666:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:672:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:675:18 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:677:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:683:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:703:8 CtxImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:705:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:711:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:723:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:734:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:740:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:746:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:757:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:762:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:768:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:779:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:784:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn fl_diverge() -> ! {
        let _a = p("fixture.rs:790:8 fl_diverge");
        panic!("fl_diverge");
    }
    struct FlD { v: String }
    impl Drop for FlD {
        fn drop(&mut self) {
            let _a = p("fixture.rs:796:12 drop");
            let v = self.v.clone();
            sink_string(v);
        }
    }
    let u: String = ctx_src;
    let x = FlD { v: "c10".to_string() };
    fl_diverge();
}

pub fn flow_unwind_drop_bound() {
    let _a = p("fixture.rs:807:8 flow_unwind_drop_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:813:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:825:8 CtxBoundImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:827:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:833:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_impl_arg() {
    let _a = p("fixture.rs:845:8 flow_unwind_drop_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:851:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:863:8 CtxImplArgImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:865:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:871:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_impl_ret() {
    let _a = p("fixture.rs:883:8 flow_unwind_drop_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:890:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:902:8 CtxMakeImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:904:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:910:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_bound_dyn() {
    let _a = p("fixture.rs:922:8 flow_unwind_drop_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:928:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:940:8 CtxDynImplI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:942:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:948:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:960:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:966:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:978:8 CtxBoundImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:980:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:986:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:998:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1004:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1016:8 CtxImplArgImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1018:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1024:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1036:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1043:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1055:8 CtxMakeImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1057:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1063:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1075:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1081:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1093:8 CtxDynImplC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1095:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1101:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_bound() {
    let _a = p("fixture.rs:1113:8 flow_unwind_drop_string_bound");
    let ctx_s = source_string();
    ctx_bound_si(&CtxBoundImplSI, ctx_s);
}

fn ctx_bound_si<CtxT: CtxBoundSI>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1119:4 ctx_bound_si");
    ctx_r.run(ctx_p);
}

trait CtxBoundSI {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSI;

impl CtxBoundSI for CtxBoundImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1131:8 CtxBoundImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1133:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1139:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_impl_arg() {
    let _a = p("fixture.rs:1151:8 flow_unwind_drop_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_si(&CtxImplArgImplSI, ctx_s);
}

fn ctx_implarg_si(ctx_r: &impl CtxImplArgSI, ctx_p: String) {
    let _a = p("fixture.rs:1157:4 ctx_implarg_si");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSI;

impl CtxImplArgSI for CtxImplArgImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1169:8 CtxImplArgImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1171:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1177:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_impl_ret() {
    let _a = p("fixture.rs:1189:8 flow_unwind_drop_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_si();
    ctx_r.run(ctx_s);
}

fn ctx_make_si() -> impl CtxMakeSI {
    let _a = p("fixture.rs:1196:4 ctx_make_si");
    CtxMakeImplSI
}

trait CtxMakeSI {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSI;

impl CtxMakeSI for CtxMakeImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1208:8 CtxMakeImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1210:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1216:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_bound_dyn() {
    let _a = p("fixture.rs:1228:8 flow_unwind_drop_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_si(&CtxDynImplSI, ctx_s);
}

fn ctx_dynarg_si(ctx_r: &dyn CtxDynSI, ctx_p: String) {
    let _a = p("fixture.rs:1234:4 ctx_dynarg_si");
    ctx_r.run(ctx_p);
}

trait CtxDynSI {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSI;

impl CtxDynSI for CtxDynImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1246:8 CtxDynImplSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1248:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1254:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1266:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1272:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1284:8 CtxBoundImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1286:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1292:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1304:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1310:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1322:8 CtxImplArgImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1324:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1330:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1342:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1349:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1361:8 CtxMakeImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1363:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1369:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1381:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1387:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1399:8 CtxDynImplSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:1401:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1407:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}
