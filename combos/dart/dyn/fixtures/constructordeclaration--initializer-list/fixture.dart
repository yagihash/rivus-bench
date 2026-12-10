import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field__dynamic_call {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__dynamic_call(int v) : a = v, b = 0;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:18:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> flow_init_list_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_init_list_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Ilflow_init_list_arg_field__dynamic_fn {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__dynamic_fn(int v) : a = v, b = 0;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__dynamic_fn(a).a;
  sink(r);
}

Future<void> flow_init_list_arg_field__dynamic_fn() async {
  p('fixture.dart:48:14 flow_init_list_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Ilflow_init_list_arg_field__fn_apply {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__fn_apply(int v) : a = v, b = 0;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__fn_apply(a).a;
  sink(r);
}

Future<void> flow_init_list_arg_field__fn_apply() async {
  p('fixture.dart:69:14 flow_init_list_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Ilctrl_1__dynamic_call {
  final int a;
  final int b;
  Ilctrl_1__dynamic_call(int v) : a = v, b = 0;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:82:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__dynamic_call(a).a;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Ilctrl_1__dynamic_fn {
  final int a;
  final int b;
  Ilctrl_1__dynamic_fn(int v) : a = v, b = 0;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:104:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__dynamic_fn(a).a;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Ilctrl_1__fn_apply {
  final int a;
  final int b;
  Ilctrl_1__fn_apply(int v) : a = v, b = 0;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:125:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__fn_apply(a).a;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Ilflow_init_list_arg_field_string__dynamic_call {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__dynamic_call(String v) : a = v, b = "";
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:146:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Ilflow_init_list_arg_field_string__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> flow_init_list_arg_field_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_init_list_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Ilflow_init_list_arg_field_string__dynamic_fn {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__dynamic_fn(String v) : a = v, b = "";
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:168:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> flow_init_list_arg_field_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_init_list_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Ilflow_init_list_arg_field_string__fn_apply {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__fn_apply(String v) : a = v, b = "";
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:189:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__fn_apply(a).a;
  sinkString(r);
}

Future<void> flow_init_list_arg_field_string__fn_apply() async {
  p('fixture.dart:197:14 flow_init_list_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Ilctrl_2__dynamic_call {
  final String a;
  final String b;
  Ilctrl_2__dynamic_call(String v) : a = v, b = "";
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:210:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Ilctrl_2__dynamic_call(a).a;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Ilctrl_2__dynamic_fn {
  final String a;
  final String b;
  Ilctrl_2__dynamic_fn(String v) : a = v, b = "";
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:232:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__dynamic_fn(a).a;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Ilctrl_2__fn_apply {
  final String a;
  final String b;
  Ilctrl_2__fn_apply(String v) : a = v, b = "";
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:253:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__fn_apply(a).a;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__dynamic_call': flow_init_list_arg_field__dynamic_call, 'flow_init_list_arg_field__dynamic_fn': flow_init_list_arg_field__dynamic_fn, 'flow_init_list_arg_field__fn_apply': flow_init_list_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_init_list_arg_field_string__dynamic_call': flow_init_list_arg_field_string__dynamic_call, 'flow_init_list_arg_field_string__dynamic_fn': flow_init_list_arg_field_string__dynamic_fn, 'flow_init_list_arg_field_string__fn_apply': flow_init_list_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
