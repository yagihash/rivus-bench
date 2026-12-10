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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__dynamic_call(a)) {
      r = x;
    }
    return r;
  }
}

Future<void> flow_async_star_yield__dynamic_call() async {
  p('fixture.dart:29:14 flow_async_star_yield__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__dynamic_fn(int v) async* {
  p('fixture.dart:37:13 giveflow_async_star_yield__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__dynamic_fn(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_async_star_yield__dynamic_fn() async {
  p('fixture.dart:53:14 flow_async_star_yield__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__fn_apply(int v) async* {
  p('fixture.dart:61:13 giveflow_async_star_yield__fn_apply');
  yield v;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__fn_apply(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_async_star_yield__fn_apply() async {
  p('fixture.dart:77:14 flow_async_star_yield__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

Stream<int> givectrl_1__dynamic_call(int v) async* {
  p('fixture.dart:84:13 givectrl_1__dynamic_call');
  yield v;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:90:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__dynamic_call(a)) {
      r = x;
    }
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> givectrl_1__dynamic_fn(int v) async* {
  p('fixture.dart:110:13 givectrl_1__dynamic_fn');
  yield v;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:115:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__dynamic_fn(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> givectrl_1__fn_apply(int v) async* {
  p('fixture.dart:134:13 givectrl_1__fn_apply');
  yield v;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:139:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__fn_apply(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__dynamic_call': flow_async_star_yield__dynamic_call, 'flow_async_star_yield__dynamic_fn': flow_async_star_yield__dynamic_fn, 'flow_async_star_yield__fn_apply': flow_async_star_yield__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
