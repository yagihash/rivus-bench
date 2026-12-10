import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__dynamic_call { lo, hi }

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:14:16 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__dynamic_call.values[a & 1].index;
    sink(r);
  }
}

Future<void> flow_enum_values_select__dynamic_call() async {
  p('fixture.dart:23:14 flow_enum_values_select__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

enum Shadeflow_enum_values_select__dynamic_fn { lo, hi }

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:32:14 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__dynamic_fn.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__dynamic_fn() async {
  p('fixture.dart:40:14 flow_enum_values_select__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

enum Shadeflow_enum_values_select__fn_apply { lo, hi }

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:49:14 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__fn_apply.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__fn_apply() async {
  p('fixture.dart:57:14 flow_enum_values_select__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

enum Shadectrl_1__dynamic_call { lo, hi }

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:66:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__dynamic_call.values[a & 1].index;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:75:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

enum Shadectrl_1__dynamic_fn { lo, hi }

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:84:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__dynamic_fn.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:92:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

enum Shadectrl_1__fn_apply { lo, hi }

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__fn_apply.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:109:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__dynamic_call': flow_enum_values_select__dynamic_call, 'flow_enum_values_select__dynamic_fn': flow_enum_values_select__dynamic_fn, 'flow_enum_values_select__fn_apply': flow_enum_values_select__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
