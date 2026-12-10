import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_named_arg_field__dynamic_call<T> {
  final T a;
  Pairflow_named_arg_field__dynamic_call.of(this.a);
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__dynamic_call<int>.of(a).a;
    sink(r);
  }
}

Future<void> flow_named_arg_field__dynamic_call() async {
  p('fixture.dart:26:14 flow_named_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Pairflow_named_arg_field__dynamic_fn<T> {
  final T a;
  Pairflow_named_arg_field__dynamic_fn.of(this.a);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__dynamic_fn<int>.of(a).a;
  sink(r);
}

Future<void> flow_named_arg_field__dynamic_fn() async {
  p('fixture.dart:46:14 flow_named_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Pairflow_named_arg_field__fn_apply<T> {
  final T a;
  Pairflow_named_arg_field__fn_apply.of(this.a);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__fn_apply<int>.of(a).a;
  sink(r);
}

Future<void> flow_named_arg_field__fn_apply() async {
  p('fixture.dart:66:14 flow_named_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Pairctrl_1__dynamic_call<T> {
  final T a;
  Pairctrl_1__dynamic_call.of(this.a);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:78:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__dynamic_call<int>.of(a).a;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Pairctrl_1__dynamic_fn<T> {
  final T a;
  Pairctrl_1__dynamic_fn.of(this.a);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__dynamic_fn<int>.of(a).a;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Pairctrl_1__fn_apply<T> {
  final T a;
  Pairctrl_1__fn_apply.of(this.a);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__fn_apply<int>.of(a).a;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:127:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Pairflow_named_arg_field_string__dynamic_call<T> {
  final T a;
  Pairflow_named_arg_field_string__dynamic_call.of(this.a);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:139:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = new Pairflow_named_arg_field_string__dynamic_call<String>.of(a).a;
    sinkString(r);
  }
}

Future<void> flow_named_arg_field_string__dynamic_call() async {
  p('fixture.dart:148:14 flow_named_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Pairflow_named_arg_field_string__dynamic_fn<T> {
  final T a;
  Pairflow_named_arg_field_string__dynamic_fn.of(this.a);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:160:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__dynamic_fn<String>.of(a).a;
  sinkString(r);
}

Future<void> flow_named_arg_field_string__dynamic_fn() async {
  p('fixture.dart:168:14 flow_named_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Pairflow_named_arg_field_string__fn_apply<T> {
  final T a;
  Pairflow_named_arg_field_string__fn_apply.of(this.a);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:180:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__fn_apply<String>.of(a).a;
  sinkString(r);
}

Future<void> flow_named_arg_field_string__fn_apply() async {
  p('fixture.dart:188:14 flow_named_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Pairctrl_2__dynamic_call<T> {
  final T a;
  Pairctrl_2__dynamic_call.of(this.a);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = new Pairctrl_2__dynamic_call<String>.of(a).a;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:209:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Pairctrl_2__dynamic_fn<T> {
  final T a;
  Pairctrl_2__dynamic_fn.of(this.a);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:221:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__dynamic_fn<String>.of(a).a;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Pairctrl_2__fn_apply<T> {
  final T a;
  Pairctrl_2__fn_apply.of(this.a);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:241:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__fn_apply<String>.of(a).a;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:249:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field__dynamic_call': flow_named_arg_field__dynamic_call, 'flow_named_arg_field__dynamic_fn': flow_named_arg_field__dynamic_fn, 'flow_named_arg_field__fn_apply': flow_named_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_named_arg_field_string__dynamic_call': flow_named_arg_field_string__dynamic_call, 'flow_named_arg_field_string__dynamic_fn': flow_named_arg_field_string__dynamic_fn, 'flow_named_arg_field_string__fn_apply': flow_named_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
