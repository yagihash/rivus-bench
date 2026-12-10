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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__dynamic_call(a)) x];
    sink(l[0]);
  }
}

Future<void> flow_await_for_elem__dynamic_call() async {
  p('fixture.dart:26:14 flow_await_for_elem__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Stream<int> genvflow_await_for_elem__dynamic_fn(int v) async* {
  p('fixture.dart:33:13 genvflow_await_for_elem__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__dynamic_fn(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__dynamic_fn() async {
  p('fixture.dart:46:14 flow_await_for_elem__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Stream<int> genvflow_await_for_elem__fn_apply(int v) async* {
  p('fixture.dart:53:13 genvflow_await_for_elem__fn_apply');
  yield v;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__fn_apply(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__fn_apply() async {
  p('fixture.dart:66:14 flow_await_for_elem__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

Stream<int> genvctrl_1__dynamic_call(int v) async* {
  p('fixture.dart:72:13 genvctrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:78:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__dynamic_call(a)) x];
    sink(l[0]);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Stream<int> genvctrl_1__dynamic_fn(int v) async* {
  p('fixture.dart:94:13 genvctrl_1__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__dynamic_fn(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Stream<int> genvctrl_1__fn_apply(int v) async* {
  p('fixture.dart:114:13 genvctrl_1__fn_apply');
  yield v;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__fn_apply(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:127:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

Stream<String> genvflow_await_for_elem_string__dynamic_call(String v) async* {
  p('fixture.dart:133:16 genvflow_await_for_elem_string__dynamic_call');
  yield v;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:139:16 CtxDynSE.m');
    final u = "c20";
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem_string__dynamic_call(a)) x];
    sinkString(l[0]);
  }
}

Future<void> flow_await_for_elem_string__dynamic_call() async {
  p('fixture.dart:148:14 flow_await_for_elem_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Stream<String> genvflow_await_for_elem_string__dynamic_fn(String v) async* {
  p('fixture.dart:155:16 genvflow_await_for_elem_string__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:160:14 ctxDynFnSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__dynamic_fn(a)) x];
  sinkString(l[0]);
}

Future<void> flow_await_for_elem_string__dynamic_fn() async {
  p('fixture.dart:168:14 flow_await_for_elem_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Stream<String> genvflow_await_for_elem_string__fn_apply(String v) async* {
  p('fixture.dart:175:16 genvflow_await_for_elem_string__fn_apply');
  yield v;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:180:14 ctxApplySE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__fn_apply(a)) x];
  sinkString(l[0]);
}

Future<void> flow_await_for_elem_string__fn_apply() async {
  p('fixture.dart:188:14 flow_await_for_elem_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

Stream<String> genvctrl_2__dynamic_call(String v) async* {
  p('fixture.dart:194:16 genvctrl_2__dynamic_call');
  yield v;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final l = [await for (final x in genvctrl_2__dynamic_call(a)) x];
    sinkString(l[0]);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:209:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Stream<String> genvctrl_2__dynamic_fn(String v) async* {
  p('fixture.dart:216:16 genvctrl_2__dynamic_fn');
  yield v;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:221:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__dynamic_fn(a)) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Stream<String> genvctrl_2__fn_apply(String v) async* {
  p('fixture.dart:236:16 genvctrl_2__fn_apply');
  yield v;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:241:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__fn_apply(a)) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:249:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__dynamic_call': flow_await_for_elem__dynamic_call, 'flow_await_for_elem__dynamic_fn': flow_await_for_elem__dynamic_fn, 'flow_await_for_elem__fn_apply': flow_await_for_elem__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_await_for_elem_string__dynamic_call': flow_await_for_elem_string__dynamic_call, 'flow_await_for_elem_string__dynamic_fn': flow_await_for_elem_string__dynamic_fn, 'flow_await_for_elem_string__fn_apply': flow_await_for_elem_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
