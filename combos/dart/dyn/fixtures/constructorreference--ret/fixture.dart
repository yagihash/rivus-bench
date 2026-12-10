import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__dynamic_call {
  final int n;
  Bxflow_tearoff_arg_field__dynamic_call.named(this.n);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__dynamic_call.named;
    final r = f(a).n;
    return r;
  }
}

Future<void> flow_tearoff_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_tearoff_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__dynamic_fn {
  final int n;
  Bxflow_tearoff_arg_field__dynamic_fn.named(this.n);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__dynamic_fn.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__dynamic_fn() async {
  p('fixture.dart:49:14 flow_tearoff_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__fn_apply {
  final int n;
  Bxflow_tearoff_arg_field__fn_apply.named(this.n);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__fn_apply.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__fn_apply() async {
  p('fixture.dart:71:14 flow_tearoff_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bxctrl_1__dynamic_call {
  final int n;
  Bxctrl_1__dynamic_call.named(this.n);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:84:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__dynamic_call.named;
    final r = f(a).n;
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

class Bxctrl_1__dynamic_fn {
  final int n;
  Bxctrl_1__dynamic_fn.named(this.n);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:107:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__dynamic_fn.named;
  final r = f(a).n;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxctrl_1__fn_apply {
  final int n;
  Bxctrl_1__fn_apply.named(this.n);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:129:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__fn_apply.named;
  final r = f(a).n;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__dynamic_call': flow_tearoff_arg_field__dynamic_call, 'flow_tearoff_arg_field__dynamic_fn': flow_tearoff_arg_field__dynamic_fn, 'flow_tearoff_arg_field__fn_apply': flow_tearoff_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
