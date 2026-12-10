import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__dynamic_call {
  final int b;
  Fiflow_init_arg_field__dynamic_call(int v) : this.b = v;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__dynamic_call(a).b;
    return r;
  }
}

Future<void> flow_init_arg_field__dynamic_call() async {
  p('fixture.dart:26:14 flow_init_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fiflow_init_arg_field__dynamic_fn {
  final int b;
  Fiflow_init_arg_field__dynamic_fn(int v) : this.b = v;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__dynamic_fn(a).b;
  return r;
}

Future<void> flow_init_arg_field__dynamic_fn() async {
  p('fixture.dart:47:14 flow_init_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fiflow_init_arg_field__fn_apply {
  final int b;
  Fiflow_init_arg_field__fn_apply(int v) : this.b = v;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__fn_apply(a).b;
  return r;
}

Future<void> flow_init_arg_field__fn_apply() async {
  p('fixture.dart:68:14 flow_init_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fictrl_1__dynamic_call {
  final int b;
  Fictrl_1__dynamic_call(int v) : this.b = v;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:81:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__dynamic_call(a).b;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:90:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fictrl_1__dynamic_fn {
  final int b;
  Fictrl_1__dynamic_fn(int v) : this.b = v;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__dynamic_fn(a).b;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fictrl_1__fn_apply {
  final int b;
  Fictrl_1__fn_apply(int v) : this.b = v;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__fn_apply(a).b;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:132:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__dynamic_call': flow_init_arg_field__dynamic_call, 'flow_init_arg_field__dynamic_fn': flow_init_arg_field__dynamic_fn, 'flow_init_arg_field__fn_apply': flow_init_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
