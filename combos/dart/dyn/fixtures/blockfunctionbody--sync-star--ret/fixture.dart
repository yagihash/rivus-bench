import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Iterable<int> giveflow_sync_star_yield__dynamic_call(int v) sync* {
  p('fixture.dart:11:15 giveflow_sync_star_yield__dynamic_call');
  yield v;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

Future<void> flow_sync_star_yield__dynamic_call() async {
  p('fixture.dart:30:14 flow_sync_star_yield__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__dynamic_fn(int v) sync* {
  p('fixture.dart:38:15 giveflow_sync_star_yield__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:43:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__dynamic_fn() async {
  p('fixture.dart:55:14 flow_sync_star_yield__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Iterable<int> giveflow_sync_star_yield__fn_apply(int v) sync* {
  p('fixture.dart:63:15 giveflow_sync_star_yield__fn_apply');
  yield v;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:68:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_sync_star_yield__fn_apply() async {
  p('fixture.dart:80:14 flow_sync_star_yield__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

Iterable<int> givectrl_1__dynamic_call(int v) sync* {
  p('fixture.dart:87:15 givectrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:93:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:106:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__dynamic_fn(int v) sync* {
  p('fixture.dart:114:15 givectrl_1__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:119:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:131:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Iterable<int> givectrl_1__fn_apply(int v) sync* {
  p('fixture.dart:139:15 givectrl_1__fn_apply');
  yield v;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:144:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:156:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__dynamic_call': flow_sync_star_yield__dynamic_call, 'flow_sync_star_yield__dynamic_fn': flow_sync_star_yield__dynamic_fn, 'flow_sync_star_yield__fn_apply': flow_sync_star_yield__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
