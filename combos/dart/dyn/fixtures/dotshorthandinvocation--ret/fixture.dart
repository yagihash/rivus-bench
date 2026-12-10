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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:22:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__dynamic_call b = .make(a);
    return b.n;
  }
}

Future<void> flow_static_call__dynamic_call() async {
  p('fixture.dart:31:14 flow_static_call__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__dynamic_fn {
  final int n;
  Dshflow_static_call__dynamic_fn(this.n);
  static Dshflow_static_call__dynamic_fn make(int n) {
    p('fixture.dart:42:42 Dshflow_static_call__dynamic_fn.make');
    final r = Dshflow_static_call__dynamic_fn(n);
    return r;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__dynamic_fn b = .make(a);
  return b.n;
}

Future<void> flow_static_call__dynamic_fn() async {
  p('fixture.dart:57:14 flow_static_call__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__fn_apply {
  final int n;
  Dshflow_static_call__fn_apply(this.n);
  static Dshflow_static_call__fn_apply make(int n) {
    p('fixture.dart:68:40 Dshflow_static_call__fn_apply.make');
    final r = Dshflow_static_call__fn_apply(n);
    return r;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__fn_apply b = .make(a);
  return b.n;
}

Future<void> flow_static_call__fn_apply() async {
  p('fixture.dart:83:14 flow_static_call__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Dshctrl_1__dynamic_call {
  final int n;
  Dshctrl_1__dynamic_call(this.n);
  static Dshctrl_1__dynamic_call make(int n) {
    p('fixture.dart:93:34 Dshctrl_1__dynamic_call.make');
    final r = Dshctrl_1__dynamic_call(n);
    return r;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:101:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__dynamic_call b = .make(a);
    return b.n;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:110:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dshctrl_1__dynamic_fn {
  final int n;
  Dshctrl_1__dynamic_fn(this.n);
  static Dshctrl_1__dynamic_fn make(int n) {
    p('fixture.dart:121:32 Dshctrl_1__dynamic_fn.make');
    final r = Dshctrl_1__dynamic_fn(n);
    return r;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:128:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__dynamic_fn b = .make(a);
  return b.n;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dshctrl_1__fn_apply {
  final int n;
  Dshctrl_1__fn_apply(this.n);
  static Dshctrl_1__fn_apply make(int n) {
    p('fixture.dart:147:30 Dshctrl_1__fn_apply.make');
    final r = Dshctrl_1__fn_apply(n);
    return r;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__fn_apply b = .make(a);
  return b.n;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__dynamic_call': flow_static_call__dynamic_call, 'flow_static_call__dynamic_fn': flow_static_call__dynamic_fn, 'flow_static_call__fn_apply': flow_static_call__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
