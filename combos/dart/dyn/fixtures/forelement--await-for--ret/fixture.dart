import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem__dynamic_call(int v) async* {
  p('fixture.dart:11:13 genvflow_await_for_elem__dynamic_call');
  yield v;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__dynamic_call(a)) x];
    return l[0];
  }
}

Future<void> flow_await_for_elem__dynamic_call() async {
  p('fixture.dart:26:14 flow_await_for_elem__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__dynamic_fn(int v) async* {
  p('fixture.dart:34:13 genvflow_await_for_elem__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__dynamic_fn(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__dynamic_fn() async {
  p('fixture.dart:47:14 flow_await_for_elem__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__fn_apply(int v) async* {
  p('fixture.dart:55:13 genvflow_await_for_elem__fn_apply');
  yield v;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__fn_apply(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__fn_apply() async {
  p('fixture.dart:68:14 flow_await_for_elem__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

Stream<int> genvctrl_1__dynamic_call(int v) async* {
  p('fixture.dart:75:13 genvctrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:81:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__dynamic_call(a)) x];
    return l[0];
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:90:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__dynamic_fn(int v) async* {
  p('fixture.dart:98:13 genvctrl_1__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__dynamic_fn(a)) x];
  return l[0];
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__fn_apply(int v) async* {
  p('fixture.dart:119:13 genvctrl_1__fn_apply');
  yield v;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__fn_apply(a)) x];
  return l[0];
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:132:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__dynamic_call': flow_await_for_elem__dynamic_call, 'flow_await_for_elem__dynamic_fn': flow_await_for_elem__dynamic_fn, 'flow_await_for_elem__fn_apply': flow_await_for_elem__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
