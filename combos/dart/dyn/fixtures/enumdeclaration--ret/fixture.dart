import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__dynamic_call { lo, hi }

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:14:15 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__dynamic_call.values[a & 1].index;
    return r;
  }
}

Future<void> flow_enum_values_select__dynamic_call() async {
  p('fixture.dart:23:14 flow_enum_values_select__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__dynamic_fn { lo, hi }

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:33:13 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__dynamic_fn.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__dynamic_fn() async {
  p('fixture.dart:41:14 flow_enum_values_select__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__fn_apply { lo, hi }

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:51:13 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__fn_apply.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__fn_apply() async {
  p('fixture.dart:59:14 flow_enum_values_select__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

enum Shadectrl_1__dynamic_call { lo, hi }

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:69:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__dynamic_call.values[a & 1].index;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:78:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

enum Shadectrl_1__dynamic_fn { lo, hi }

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:88:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__dynamic_fn.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:96:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

enum Shadectrl_1__fn_apply { lo, hi }

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:106:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__fn_apply.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:114:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__dynamic_call': flow_enum_values_select__dynamic_call, 'flow_enum_values_select__dynamic_fn': flow_enum_values_select__dynamic_fn, 'flow_enum_values_select__fn_apply': flow_enum_values_select__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
