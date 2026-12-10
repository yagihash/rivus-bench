import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynI.m');
    final u = 30;
    final r = ctxSrc <= 20;
    sink(r ? 1 : 0);
  }
}

Future<void> flow_left__dynamic_call() async {
  p('fixture.dart:20:14 flow_left__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:27:14 ctxDynFnI');
  final u = 30;
  final r = ctxSrc <= 20;
  sink(r ? 1 : 0);
}

Future<void> flow_left__dynamic_fn() async {
  p('fixture.dart:34:14 flow_left__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:41:14 ctxApplyI');
  final u = 30;
  final r = ctxSrc <= 20;
  sink(r ? 1 : 0);
}

Future<void> flow_left__fn_apply() async {
  p('fixture.dart:48:14 flow_left__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:55:16 CtxDynC.m');
    final u = ctxSrc;
    final r = 10 <= 20;
    sink(r ? 1 : 0);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:63:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:70:14 ctxDynFnC');
  final u = ctxSrc;
  final r = 10 <= 20;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:77:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:84:14 ctxApplyC');
  final u = ctxSrc;
  final r = 10 <= 20;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:91:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__dynamic_call': flow_left__dynamic_call, 'flow_left__dynamic_fn': flow_left__dynamic_fn, 'flow_left__fn_apply': flow_left__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
