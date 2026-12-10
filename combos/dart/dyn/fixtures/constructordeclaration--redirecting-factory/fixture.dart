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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__dynamic_call(a).n;
    sink(r);
  }
}

Future<void> flow_redirect_arg_field__dynamic_call() async {
  p('fixture.dart:29:14 flow_redirect_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Dotflow_redirect_arg_field__dynamic_fn {
  final int n;

  factory Dotflow_redirect_arg_field__dynamic_fn(int n) = Dotflow_redirect_arg_field__dynamic_fn._;

  Dotflow_redirect_arg_field__dynamic_fn._(this.n);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__dynamic_fn(a).n;
  sink(r);
}

Future<void> flow_redirect_arg_field__dynamic_fn() async {
  p('fixture.dart:52:14 flow_redirect_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Dotflow_redirect_arg_field__fn_apply {
  final int n;

  factory Dotflow_redirect_arg_field__fn_apply(int n) = Dotflow_redirect_arg_field__fn_apply._;

  Dotflow_redirect_arg_field__fn_apply._(this.n);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__fn_apply(a).n;
  sink(r);
}

Future<void> flow_redirect_arg_field__fn_apply() async {
  p('fixture.dart:75:14 flow_redirect_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Dotctrl_1__dynamic_call {
  final int n;

  factory Dotctrl_1__dynamic_call(int n) = Dotctrl_1__dynamic_call._;

  Dotctrl_1__dynamic_call._(this.n);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:90:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__dynamic_call(a).n;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Dotctrl_1__dynamic_fn {
  final int n;

  factory Dotctrl_1__dynamic_fn(int n) = Dotctrl_1__dynamic_fn._;

  Dotctrl_1__dynamic_fn._(this.n);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__dynamic_fn(a).n;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Dotctrl_1__fn_apply {
  final int n;

  factory Dotctrl_1__fn_apply(int n) = Dotctrl_1__fn_apply._;

  Dotctrl_1__fn_apply._(this.n);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__fn_apply(a).n;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Dotflow_redirect_arg_field_string__dynamic_call {
  final String n;

  factory Dotflow_redirect_arg_field_string__dynamic_call(String n) = Dotflow_redirect_arg_field_string__dynamic_call._;

  Dotflow_redirect_arg_field_string__dynamic_call._(this.n);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:160:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Dotflow_redirect_arg_field_string__dynamic_call(a).n;
    sinkString(r);
  }
}

Future<void> flow_redirect_arg_field_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_redirect_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Dotflow_redirect_arg_field_string__dynamic_fn {
  final String n;

  factory Dotflow_redirect_arg_field_string__dynamic_fn(String n) = Dotflow_redirect_arg_field_string__dynamic_fn._;

  Dotflow_redirect_arg_field_string__dynamic_fn._(this.n);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:184:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__dynamic_fn(a).n;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_redirect_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Dotflow_redirect_arg_field_string__fn_apply {
  final String n;

  factory Dotflow_redirect_arg_field_string__fn_apply(String n) = Dotflow_redirect_arg_field_string__fn_apply._;

  Dotflow_redirect_arg_field_string__fn_apply._(this.n);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:207:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__fn_apply(a).n;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__fn_apply() async {
  p('fixture.dart:215:14 flow_redirect_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Dotctrl_2__dynamic_call {
  final String n;

  factory Dotctrl_2__dynamic_call(String n) = Dotctrl_2__dynamic_call._;

  Dotctrl_2__dynamic_call._(this.n);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:230:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Dotctrl_2__dynamic_call(a).n;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Dotctrl_2__dynamic_fn {
  final String n;

  factory Dotctrl_2__dynamic_fn(String n) = Dotctrl_2__dynamic_fn._;

  Dotctrl_2__dynamic_fn._(this.n);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:254:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__dynamic_fn(a).n;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Dotctrl_2__fn_apply {
  final String n;

  factory Dotctrl_2__fn_apply(String n) = Dotctrl_2__fn_apply._;

  Dotctrl_2__fn_apply._(this.n);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:277:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__fn_apply(a).n;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__dynamic_call': flow_redirect_arg_field__dynamic_call, 'flow_redirect_arg_field__dynamic_fn': flow_redirect_arg_field__dynamic_fn, 'flow_redirect_arg_field__fn_apply': flow_redirect_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_redirect_arg_field_string__dynamic_call': flow_redirect_arg_field_string__dynamic_call, 'flow_redirect_arg_field_string__dynamic_fn': flow_redirect_arg_field_string__dynamic_fn, 'flow_redirect_arg_field_string__fn_apply': flow_redirect_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
