import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:12:15 CtxDynI.m');
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
  }
}

Future<void> flow_type_test__dynamic_call() async {
  p('fixture.dart:22:14 flow_type_test__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:30:13 ctxDynFnI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__dynamic_fn() async {
  p('fixture.dart:39:14 flow_type_test__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:47:13 ctxApplyI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__fn_apply() async {
  p('fixture.dart:56:14 flow_type_test__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:64:15 CtxDynC.m');
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:74:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:82:13 ctxDynFnC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:99:13 ctxApplyC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:108:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_type_test__dynamic_call': flow_type_test__dynamic_call, 'flow_type_test__dynamic_fn': flow_type_test__dynamic_fn, 'flow_type_test__fn_apply': flow_type_test__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
