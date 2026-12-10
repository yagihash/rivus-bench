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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = giveflow_sync_star_yield__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_sync_star_yield__dynamic_call() async {
  p('fixture.dart:30:14 flow_sync_star_yield__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Iterable<int> giveflow_sync_star_yield__dynamic_fn(int v) sync* {
  p('fixture.dart:37:15 giveflow_sync_star_yield__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__dynamic_fn() async {
  p('fixture.dart:54:14 flow_sync_star_yield__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Iterable<int> giveflow_sync_star_yield__fn_apply(int v) sync* {
  p('fixture.dart:61:15 giveflow_sync_star_yield__fn_apply');
  yield v;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:66:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_sync_star_yield__fn_apply() async {
  p('fixture.dart:78:14 flow_sync_star_yield__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

Iterable<int> givectrl_1__dynamic_call(int v) sync* {
  p('fixture.dart:84:15 givectrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:90:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = givectrl_1__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:103:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Iterable<int> givectrl_1__dynamic_fn(int v) sync* {
  p('fixture.dart:110:15 givectrl_1__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Iterable<int> givectrl_1__fn_apply(int v) sync* {
  p('fixture.dart:134:15 givectrl_1__fn_apply');
  yield v;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:139:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:151:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

Iterable<String> giveflow_sync_star_yield_string__dynamic_call(String v) sync* {
  p('fixture.dart:157:18 giveflow_sync_star_yield_string__dynamic_call');
  yield v;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:163:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = giveflow_sync_star_yield_string__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_sync_star_yield_string__dynamic_call() async {
  p('fixture.dart:176:14 flow_sync_star_yield_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__dynamic_fn(String v) sync* {
  p('fixture.dart:183:18 giveflow_sync_star_yield_string__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:188:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__dynamic_fn() async {
  p('fixture.dart:200:14 flow_sync_star_yield_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Iterable<String> giveflow_sync_star_yield_string__fn_apply(String v) sync* {
  p('fixture.dart:207:18 giveflow_sync_star_yield_string__fn_apply');
  yield v;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:212:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_sync_star_yield_string__fn_apply() async {
  p('fixture.dart:224:14 flow_sync_star_yield_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

Iterable<String> givectrl_2__dynamic_call(String v) sync* {
  p('fixture.dart:230:18 givectrl_2__dynamic_call');
  yield v;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:236:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = givectrl_2__dynamic_call(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:249:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Iterable<String> givectrl_2__dynamic_fn(String v) sync* {
  p('fixture.dart:256:18 givectrl_2__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:261:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__dynamic_fn(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:273:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Iterable<String> givectrl_2__fn_apply(String v) sync* {
  p('fixture.dart:280:18 givectrl_2__fn_apply');
  yield v;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:285:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__fn_apply(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:297:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_star_yield__dynamic_call': flow_sync_star_yield__dynamic_call, 'flow_sync_star_yield__dynamic_fn': flow_sync_star_yield__dynamic_fn, 'flow_sync_star_yield__fn_apply': flow_sync_star_yield__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_sync_star_yield_string__dynamic_call': flow_sync_star_yield_string__dynamic_call, 'flow_sync_star_yield_string__dynamic_fn': flow_sync_star_yield_string__dynamic_fn, 'flow_sync_star_yield_string__fn_apply': flow_sync_star_yield_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
