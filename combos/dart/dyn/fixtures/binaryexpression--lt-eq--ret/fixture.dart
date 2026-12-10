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
    final r = ctxSrc <= 20;
    return r ? 1 : 0;
  }
}

Future<void> flow_left__dynamic_call() async {
  p('fixture.dart:20:14 flow_left__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:28:13 ctxDynFnI');
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

Future<void> flow_left__dynamic_fn() async {
  p('fixture.dart:35:14 flow_left__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:43:13 ctxApplyI');
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

Future<void> flow_left__fn_apply() async {
  p('fixture.dart:50:14 flow_left__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:58:15 CtxDynC.m');
    final u = ctxSrc;
    final r = 10 <= 20;
    return r ? 1 : 0;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:66:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:74:13 ctxDynFnC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:81:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:89:13 ctxApplyC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:96:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__dynamic_call': flow_left__dynamic_call, 'flow_left__dynamic_fn': flow_left__dynamic_fn, 'flow_left__fn_apply': flow_left__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
