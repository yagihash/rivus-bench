import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__dynamic_call {
  final int n;
  Dshflow_static_call__dynamic_call(this.n);
  static Dshflow_static_call__dynamic_call make(int n) {
    p('fixture.dart:14:44 Dshflow_static_call__dynamic_call.make');
    final r = Dshflow_static_call__dynamic_call(n);
    return r;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:22:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__dynamic_call b = .make(a);
    sink(b.n);
  }
}

Future<void> flow_static_call__dynamic_call() async {
  p('fixture.dart:31:14 flow_static_call__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Dshflow_static_call__dynamic_fn {
  final int n;
  Dshflow_static_call__dynamic_fn(this.n);
  static Dshflow_static_call__dynamic_fn make(int n) {
    p('fixture.dart:41:42 Dshflow_static_call__dynamic_fn.make');
    final r = Dshflow_static_call__dynamic_fn(n);
    return r;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__dynamic_fn b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__dynamic_fn() async {
  p('fixture.dart:56:14 flow_static_call__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Dshflow_static_call__fn_apply {
  final int n;
  Dshflow_static_call__fn_apply(this.n);
  static Dshflow_static_call__fn_apply make(int n) {
    p('fixture.dart:66:40 Dshflow_static_call__fn_apply.make');
    final r = Dshflow_static_call__fn_apply(n);
    return r;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__fn_apply b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__fn_apply() async {
  p('fixture.dart:81:14 flow_static_call__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Dshctrl_1__dynamic_call {
  final int n;
  Dshctrl_1__dynamic_call(this.n);
  static Dshctrl_1__dynamic_call make(int n) {
    p('fixture.dart:90:34 Dshctrl_1__dynamic_call.make');
    final r = Dshctrl_1__dynamic_call(n);
    return r;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:98:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__dynamic_call b = .make(a);
    sink(b.n);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Dshctrl_1__dynamic_fn {
  final int n;
  Dshctrl_1__dynamic_fn(this.n);
  static Dshctrl_1__dynamic_fn make(int n) {
    p('fixture.dart:117:32 Dshctrl_1__dynamic_fn.make');
    final r = Dshctrl_1__dynamic_fn(n);
    return r;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__dynamic_fn b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:132:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Dshctrl_1__fn_apply {
  final int n;
  Dshctrl_1__fn_apply(this.n);
  static Dshctrl_1__fn_apply make(int n) {
    p('fixture.dart:142:30 Dshctrl_1__fn_apply.make');
    final r = Dshctrl_1__fn_apply(n);
    return r;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__fn_apply b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:157:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Dshflow_static_call_string__dynamic_call {
  final String n;
  Dshflow_static_call_string__dynamic_call(this.n);
  static Dshflow_static_call_string__dynamic_call make(String n) {
    p('fixture.dart:166:51 Dshflow_static_call_string__dynamic_call.make');
    final r = Dshflow_static_call_string__dynamic_call(n);
    return r;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:174:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__dynamic_call b = .make(a);
    sinkString(b.n);
  }
}

Future<void> flow_static_call_string__dynamic_call() async {
  p('fixture.dart:183:14 flow_static_call_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Dshflow_static_call_string__dynamic_fn {
  final String n;
  Dshflow_static_call_string__dynamic_fn(this.n);
  static Dshflow_static_call_string__dynamic_fn make(String n) {
    p('fixture.dart:193:49 Dshflow_static_call_string__dynamic_fn.make');
    final r = Dshflow_static_call_string__dynamic_fn(n);
    return r;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__dynamic_fn b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__dynamic_fn() async {
  p('fixture.dart:208:14 flow_static_call_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Dshflow_static_call_string__fn_apply {
  final String n;
  Dshflow_static_call_string__fn_apply(this.n);
  static Dshflow_static_call_string__fn_apply make(String n) {
    p('fixture.dart:218:47 Dshflow_static_call_string__fn_apply.make');
    final r = Dshflow_static_call_string__fn_apply(n);
    return r;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__fn_apply b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__fn_apply() async {
  p('fixture.dart:233:14 flow_static_call_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Dshctrl_2__dynamic_call {
  final String n;
  Dshctrl_2__dynamic_call(this.n);
  static Dshctrl_2__dynamic_call make(String n) {
    p('fixture.dart:242:34 Dshctrl_2__dynamic_call.make');
    final r = Dshctrl_2__dynamic_call(n);
    return r;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:250:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__dynamic_call b = .make(a);
    sinkString(b.n);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:259:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Dshctrl_2__dynamic_fn {
  final String n;
  Dshctrl_2__dynamic_fn(this.n);
  static Dshctrl_2__dynamic_fn make(String n) {
    p('fixture.dart:269:32 Dshctrl_2__dynamic_fn.make');
    final r = Dshctrl_2__dynamic_fn(n);
    return r;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__dynamic_fn b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:284:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Dshctrl_2__fn_apply {
  final String n;
  Dshctrl_2__fn_apply(this.n);
  static Dshctrl_2__fn_apply make(String n) {
    p('fixture.dart:294:30 Dshctrl_2__fn_apply.make');
    final r = Dshctrl_2__fn_apply(n);
    return r;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:301:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__fn_apply b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:309:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__dynamic_call': flow_static_call__dynamic_call, 'flow_static_call__dynamic_fn': flow_static_call__dynamic_fn, 'flow_static_call__fn_apply': flow_static_call__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_static_call_string__dynamic_call': flow_static_call_string__dynamic_call, 'flow_static_call_string__dynamic_fn': flow_static_call_string__dynamic_fn, 'flow_static_call_string__fn_apply': flow_static_call_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
