import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__dynamic_call(final int x, var int y) {
  this {
    p('fixture.dart:12:3 Pdflow_primary_arg_field__dynamic_call');
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:18:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__dynamic_call(a, -5).x;
    return r;
  }
}

Future<void> flow_primary_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_primary_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Pdflow_primary_arg_field__dynamic_fn(final int x, var int y) {
  this {
    p('fixture.dart:36:3 Pdflow_primary_arg_field__dynamic_fn');
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__dynamic_fn(a, -5).x;
  return r;
}

Future<void> flow_primary_arg_field__dynamic_fn() async {
  p('fixture.dart:49:14 flow_primary_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Pdflow_primary_arg_field__fn_apply(final int x, var int y) {
  this {
    p('fixture.dart:58:3 Pdflow_primary_arg_field__fn_apply');
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__fn_apply(a, -5).x;
  return r;
}

Future<void> flow_primary_arg_field__fn_apply() async {
  p('fixture.dart:71:14 flow_primary_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Pdctrl_1__dynamic_call(final int x, var int y) {
  this {
    p('fixture.dart:79:3 Pdctrl_1__dynamic_call');
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:85:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__dynamic_call(a, -5).x;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:94:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Pdctrl_1__dynamic_fn(final int x, var int y) {
  this {
    p('fixture.dart:103:3 Pdctrl_1__dynamic_fn');
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:108:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__dynamic_fn(a, -5).x;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Pdctrl_1__fn_apply(final int x, var int y) {
  this {
    p('fixture.dart:125:3 Pdctrl_1__fn_apply');
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:130:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__fn_apply(a, -5).x;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__dynamic_call': flow_primary_arg_field__dynamic_call, 'flow_primary_arg_field__dynamic_fn': flow_primary_arg_field__dynamic_fn, 'flow_primary_arg_field__fn_apply': flow_primary_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
