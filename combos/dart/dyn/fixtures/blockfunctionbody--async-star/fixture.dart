import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__dynamic_call(int v) async* {
  p('fixture.dart:11:13 giveflow_async_star_yield__dynamic_call');
  yield v;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__dynamic_call(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_async_star_yield__dynamic_call() async {
  p('fixture.dart:29:14 flow_async_star_yield__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Stream<int> giveflow_async_star_yield__dynamic_fn(int v) async* {
  p('fixture.dart:36:13 giveflow_async_star_yield__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__dynamic_fn(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__dynamic_fn() async {
  p('fixture.dart:52:14 flow_async_star_yield__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Stream<int> giveflow_async_star_yield__fn_apply(int v) async* {
  p('fixture.dart:59:13 giveflow_async_star_yield__fn_apply');
  yield v;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__fn_apply(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__fn_apply() async {
  p('fixture.dart:75:14 flow_async_star_yield__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

Stream<int> givectrl_1__dynamic_call(int v) async* {
  p('fixture.dart:81:13 givectrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:87:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__dynamic_call(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Stream<int> givectrl_1__dynamic_fn(int v) async* {
  p('fixture.dart:106:13 givectrl_1__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:111:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__dynamic_fn(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Stream<int> givectrl_1__fn_apply(int v) async* {
  p('fixture.dart:129:13 givectrl_1__fn_apply');
  yield v;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:134:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__fn_apply(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

Stream<String> giveflow_async_star_yield_string__dynamic_call(String v) async* {
  p('fixture.dart:151:16 giveflow_async_star_yield_string__dynamic_call');
  yield v;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:157:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in giveflow_async_star_yield_string__dynamic_call(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_async_star_yield_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_async_star_yield_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Stream<String> giveflow_async_star_yield_string__dynamic_fn(String v) async* {
  p('fixture.dart:176:16 giveflow_async_star_yield_string__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:181:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__dynamic_fn(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_async_star_yield_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Stream<String> giveflow_async_star_yield_string__fn_apply(String v) async* {
  p('fixture.dart:199:16 giveflow_async_star_yield_string__fn_apply');
  yield v;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:204:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__fn_apply(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__fn_apply() async {
  p('fixture.dart:215:14 flow_async_star_yield_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

Stream<String> givectrl_2__dynamic_call(String v) async* {
  p('fixture.dart:221:16 givectrl_2__dynamic_call');
  yield v;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:227:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in givectrl_2__dynamic_call(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Stream<String> givectrl_2__dynamic_fn(String v) async* {
  p('fixture.dart:246:16 givectrl_2__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:251:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__dynamic_fn(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Stream<String> givectrl_2__fn_apply(String v) async* {
  p('fixture.dart:269:16 givectrl_2__fn_apply');
  yield v;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:274:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__fn_apply(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__dynamic_call': flow_async_star_yield__dynamic_call, 'flow_async_star_yield__dynamic_fn': flow_async_star_yield__dynamic_fn, 'flow_async_star_yield__fn_apply': flow_async_star_yield__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_async_star_yield_string__dynamic_call': flow_async_star_yield_string__dynamic_call, 'flow_async_star_yield_string__dynamic_fn': flow_async_star_yield_string__dynamic_fn, 'flow_async_star_yield_string__fn_apply': flow_async_star_yield_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
