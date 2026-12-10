import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> flow_await_future_value__dynamic_call() async {
  p('fixture.dart:21:14 flow_await_future_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:28:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__dynamic_fn() async {
  p('fixture.dart:36:14 flow_await_future_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__fn_apply() async {
  p('fixture.dart:51:14 flow_await_future_value__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:58:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:67:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:74:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:82:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:89:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:97:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:104:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

Future<void> flow_await_future_value_string__dynamic_call() async {
  p('fixture.dart:113:14 flow_await_future_value_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:120:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> flow_await_future_value_string__dynamic_fn() async {
  p('fixture.dart:128:14 flow_await_future_value_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:135:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> flow_await_future_value_string__fn_apply() async {
  p('fixture.dart:143:14 flow_await_future_value_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:150:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:159:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:166:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:174:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:181:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:189:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__dynamic_call': flow_await_future_value__dynamic_call, 'flow_await_future_value__dynamic_fn': flow_await_future_value__dynamic_fn, 'flow_await_future_value__fn_apply': flow_await_future_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_await_future_value_string__dynamic_call': flow_await_future_value_string__dynamic_call, 'flow_await_future_value_string__dynamic_fn': flow_await_future_value_string__dynamic_fn, 'flow_await_future_value_string__fn_apply': flow_await_future_value_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
