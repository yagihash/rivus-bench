import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field__dynamic_call {
  final int n;

  factory Dotflow_redirect_arg_field__dynamic_call(int n) = Dotflow_redirect_arg_field__dynamic_call._;

  Dotflow_redirect_arg_field__dynamic_call._(this.n);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__dynamic_call(a).n;
    return r;
  }
}

Future<void> flow_redirect_arg_field__dynamic_call() async {
  p('fixture.dart:29:14 flow_redirect_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__dynamic_fn {
  final int n;

  factory Dotflow_redirect_arg_field__dynamic_fn(int n) = Dotflow_redirect_arg_field__dynamic_fn._;

  Dotflow_redirect_arg_field__dynamic_fn._(this.n);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:45:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__dynamic_fn(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__dynamic_fn() async {
  p('fixture.dart:53:14 flow_redirect_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__fn_apply {
  final int n;

  factory Dotflow_redirect_arg_field__fn_apply(int n) = Dotflow_redirect_arg_field__fn_apply._;

  Dotflow_redirect_arg_field__fn_apply._(this.n);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:69:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__fn_apply(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__fn_apply() async {
  p('fixture.dart:77:14 flow_redirect_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Dotctrl_1__dynamic_call {
  final int n;

  factory Dotctrl_1__dynamic_call(int n) = Dotctrl_1__dynamic_call._;

  Dotctrl_1__dynamic_call._(this.n);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:93:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__dynamic_call(a).n;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Dotctrl_1__dynamic_fn {
  final int n;

  factory Dotctrl_1__dynamic_fn(int n) = Dotctrl_1__dynamic_fn._;

  Dotctrl_1__dynamic_fn._(this.n);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:118:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__dynamic_fn(a).n;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Dotctrl_1__fn_apply {
  final int n;

  factory Dotctrl_1__fn_apply(int n) = Dotctrl_1__fn_apply._;

  Dotctrl_1__fn_apply._(this.n);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:142:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__fn_apply(a).n;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__dynamic_call': flow_redirect_arg_field__dynamic_call, 'flow_redirect_arg_field__dynamic_fn': flow_redirect_arg_field__dynamic_fn, 'flow_redirect_arg_field__fn_apply': flow_redirect_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
