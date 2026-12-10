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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:18:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__dynamic_call(a).a;
    return r;
  }
}

Future<void> flow_init_list_arg_field__dynamic_call() async {
  p('fixture.dart:27:14 flow_init_list_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Ilflow_init_list_arg_field__dynamic_fn {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__dynamic_fn(int v) : a = v, b = 0;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__dynamic_fn(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__dynamic_fn() async {
  p('fixture.dart:49:14 flow_init_list_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ilflow_init_list_arg_field__fn_apply {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__fn_apply(int v) : a = v, b = 0;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__fn_apply(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__fn_apply() async {
  p('fixture.dart:71:14 flow_init_list_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Ilctrl_1__dynamic_call {
  final int a;
  final int b;
  Ilctrl_1__dynamic_call(int v) : a = v, b = 0;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:85:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__dynamic_call(a).a;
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

class Ilctrl_1__dynamic_fn {
  final int a;
  final int b;
  Ilctrl_1__dynamic_fn(int v) : a = v, b = 0;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:108:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__dynamic_fn(a).a;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ilctrl_1__fn_apply {
  final int a;
  final int b;
  Ilctrl_1__fn_apply(int v) : a = v, b = 0;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:130:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__fn_apply(a).a;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__dynamic_call': flow_init_list_arg_field__dynamic_call, 'flow_init_list_arg_field__dynamic_fn': flow_init_list_arg_field__dynamic_fn, 'flow_init_list_arg_field__fn_apply': flow_init_list_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
