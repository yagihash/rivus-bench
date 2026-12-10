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
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    return r;
  }
}

Future<void> flow_declared_element__dynamic_call() async {
  p('fixture.dart:24:14 flow_declared_element__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  return r;
}

Future<void> flow_declared_element__dynamic_fn() async {
  p('fixture.dart:43:14 flow_declared_element__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  return r;
}

Future<void> flow_declared_element__fn_apply() async {
  p('fixture.dart:62:14 flow_declared_element__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:70:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:82:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:90:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:101:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:109:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:120:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declared_element__dynamic_call': flow_declared_element__dynamic_call, 'flow_declared_element__dynamic_fn': flow_declared_element__dynamic_fn, 'flow_declared_element__fn_apply': flow_declared_element__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
