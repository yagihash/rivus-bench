import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__dynamic_call {
  final int n;
  Shapeflow_factory_arg_field__dynamic_call._(this.n);

  factory Shapeflow_factory_arg_field__dynamic_call(int n) {
    p('fixture.dart:15:11 Shapeflow_factory_arg_field__dynamic_call');
    return Shapeflow_factory_arg_field__dynamic_call._(n);
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:22:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__dynamic_call(a).n;
    return r;
  }
}

Future<void> flow_factory_arg_field__dynamic_call() async {
  p('fixture.dart:31:14 flow_factory_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__dynamic_fn {
  final int n;
  Shapeflow_factory_arg_field__dynamic_fn._(this.n);

  factory Shapeflow_factory_arg_field__dynamic_fn(int n) {
    p('fixture.dart:43:11 Shapeflow_factory_arg_field__dynamic_fn');
    return Shapeflow_factory_arg_field__dynamic_fn._(n);
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__dynamic_fn(a).n;
  return r;
}

Future<void> flow_factory_arg_field__dynamic_fn() async {
  p('fixture.dart:57:14 flow_factory_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__fn_apply {
  final int n;
  Shapeflow_factory_arg_field__fn_apply._(this.n);

  factory Shapeflow_factory_arg_field__fn_apply(int n) {
    p('fixture.dart:69:11 Shapeflow_factory_arg_field__fn_apply');
    return Shapeflow_factory_arg_field__fn_apply._(n);
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__fn_apply(a).n;
  return r;
}

Future<void> flow_factory_arg_field__fn_apply() async {
  p('fixture.dart:83:14 flow_factory_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Shapectrl_1__dynamic_call {
  final int n;
  Shapectrl_1__dynamic_call._(this.n);

  factory Shapectrl_1__dynamic_call(int n) {
    p('fixture.dart:94:11 Shapectrl_1__dynamic_call');
    return Shapectrl_1__dynamic_call._(n);
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:101:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__dynamic_call(a).n;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:110:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Shapectrl_1__dynamic_fn {
  final int n;
  Shapectrl_1__dynamic_fn._(this.n);

  factory Shapectrl_1__dynamic_fn(int n) {
    p('fixture.dart:122:11 Shapectrl_1__dynamic_fn');
    return Shapectrl_1__dynamic_fn._(n);
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:128:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__dynamic_fn(a).n;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Shapectrl_1__fn_apply {
  final int n;
  Shapectrl_1__fn_apply._(this.n);

  factory Shapectrl_1__fn_apply(int n) {
    p('fixture.dart:148:11 Shapectrl_1__fn_apply');
    return Shapectrl_1__fn_apply._(n);
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__fn_apply(a).n;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__dynamic_call': flow_factory_arg_field__dynamic_call, 'flow_factory_arg_field__dynamic_fn': flow_factory_arg_field__dynamic_fn, 'flow_factory_arg_field__fn_apply': flow_factory_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
