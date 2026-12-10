import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__dynamic_call {
  final int n;
  Dshflow_static_field__dynamic_call(this.n);
  static Dshflow_static_field__dynamic_call last = Dshflow_static_field__dynamic_call(0);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:18:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__dynamic_call.last = Dshflow_static_field__dynamic_call(a);
    final Dshflow_static_field__dynamic_call b = .last;
    return b.n;
  }
}

Future<void> flow_static_field__dynamic_call() async {
  p('fixture.dart:28:14 flow_static_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dshflow_static_field__dynamic_fn {
  final int n;
  Dshflow_static_field__dynamic_fn(this.n);
  static Dshflow_static_field__dynamic_fn last = Dshflow_static_field__dynamic_fn(0);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__dynamic_fn.last = Dshflow_static_field__dynamic_fn(a);
  final Dshflow_static_field__dynamic_fn b = .last;
  return b.n;
}

Future<void> flow_static_field__dynamic_fn() async {
  p('fixture.dart:51:14 flow_static_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dshflow_static_field__fn_apply {
  final int n;
  Dshflow_static_field__fn_apply(this.n);
  static Dshflow_static_field__fn_apply last = Dshflow_static_field__fn_apply(0);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__fn_apply.last = Dshflow_static_field__fn_apply(a);
  final Dshflow_static_field__fn_apply b = .last;
  return b.n;
}

Future<void> flow_static_field__fn_apply() async {
  p('fixture.dart:74:14 flow_static_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Dshctrl_1__dynamic_call {
  final int n;
  Dshctrl_1__dynamic_call(this.n);
  static Dshctrl_1__dynamic_call last = Dshctrl_1__dynamic_call(0);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:88:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__dynamic_call.last = Dshctrl_1__dynamic_call(a);
    final Dshctrl_1__dynamic_call b = .last;
    return b.n;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:98:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dshctrl_1__dynamic_fn {
  final int n;
  Dshctrl_1__dynamic_fn(this.n);
  static Dshctrl_1__dynamic_fn last = Dshctrl_1__dynamic_fn(0);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:112:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__dynamic_fn.last = Dshctrl_1__dynamic_fn(a);
  final Dshctrl_1__dynamic_fn b = .last;
  return b.n;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:121:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dshctrl_1__fn_apply {
  final int n;
  Dshctrl_1__fn_apply(this.n);
  static Dshctrl_1__fn_apply last = Dshctrl_1__fn_apply(0);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:135:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__fn_apply.last = Dshctrl_1__fn_apply(a);
  final Dshctrl_1__fn_apply b = .last;
  return b.n;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:144:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__dynamic_call': flow_static_field__dynamic_call, 'flow_static_field__dynamic_fn': flow_static_field__dynamic_fn, 'flow_static_field__fn_apply': flow_static_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
