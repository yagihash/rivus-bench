import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:12:15 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: 0};
    return m[k & 1] ?? -5;
  }
}

Future<void> flow_entry_value__dynamic_call() async {
  p('fixture.dart:22:14 flow_entry_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:30:13 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__dynamic_fn() async {
  p('fixture.dart:39:14 flow_entry_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:47:13 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__fn_apply() async {
  p('fixture.dart:56:14 flow_entry_value__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:64:15 CtxDynI.m');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final m = {0: a, 1: 0};
    return m[k & 1] ?? -5;
  }
}

Future<void> flow_entry_lookup__dynamic_call() async {
  p('fixture.dart:74:14 flow_entry_lookup__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:82:13 ctxDynFnI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__dynamic_fn() async {
  p('fixture.dart:91:14 flow_entry_lookup__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:99:13 ctxApplyI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__fn_apply() async {
  p('fixture.dart:108:14 flow_entry_lookup__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:116:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final m = {0: a, 1: 0};
    return m[k & 1] ?? -5;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:134:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:143:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:160:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_entry_value__dynamic_call': flow_entry_value__dynamic_call, 'flow_entry_value__dynamic_fn': flow_entry_value__dynamic_fn, 'flow_entry_value__fn_apply': flow_entry_value__fn_apply, 'flow_entry_lookup__dynamic_call': flow_entry_lookup__dynamic_call, 'flow_entry_lookup__dynamic_fn': flow_entry_lookup__dynamic_fn, 'flow_entry_lookup__fn_apply': flow_entry_lookup__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
