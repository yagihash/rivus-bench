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
    var ctxRes = 0;
    final l = [(10, ctxSrc)];
    final u = 30;
    for (var (a, b) in l) {
      ctxRes = b;
    }
    return ctxRes;
  }
}

Future<void> flow_foreachpat_second__dynamic_call() async {
  p('fixture.dart:24:14 flow_foreachpat_second__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:13 ctxDynFnE');
  var ctxRes = 0;
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    ctxRes = b;
  }
  return ctxRes;
}

Future<void> flow_foreachpat_second__dynamic_fn() async {
  p('fixture.dart:43:14 flow_foreachpat_second__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxApplyE');
  var ctxRes = 0;
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    ctxRes = b;
  }
  return ctxRes;
}

Future<void> flow_foreachpat_second__fn_apply() async {
  p('fixture.dart:62:14 flow_foreachpat_second__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:70:15 CtxDynC.m');
    var ctxRes = 0;
    final l = [(10, 20)];
    final u = ctxSrc;
    for (var (a, b) in l) {
      ctxRes = b;
    }
    return ctxRes;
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
  var ctxRes = 0;
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    ctxRes = b;
  }
  return ctxRes;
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
  var ctxRes = 0;
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    ctxRes = b;
  }
  return ctxRes;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:120:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachpat_second__dynamic_call': flow_foreachpat_second__dynamic_call, 'flow_foreachpat_second__dynamic_fn': flow_foreachpat_second__dynamic_fn, 'flow_foreachpat_second__fn_apply': flow_foreachpat_second__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
