import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__dynamic_call(int a, int b) async* {
  p('fixture.dart:11:13 genflow_awaitfor_first__dynamic_call');
  yield a;
  yield b;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:18:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__dynamic_call(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> flow_awaitfor_first__dynamic_call() async {
  p('fixture.dart:35:14 flow_awaitfor_first__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__dynamic_fn(int a, int b) async* {
  p('fixture.dart:43:13 genflow_awaitfor_first__dynamic_fn');
  yield a;
  yield b;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__dynamic_fn(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_first__dynamic_fn() async {
  p('fixture.dart:65:14 flow_awaitfor_first__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__fn_apply(int a, int b) async* {
  p('fixture.dart:73:13 genflow_awaitfor_first__fn_apply');
  yield a;
  yield b;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:79:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__fn_apply(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_first__fn_apply() async {
  p('fixture.dart:95:14 flow_awaitfor_first__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__dynamic_call(int a, int b) async* {
  p('fixture.dart:102:13 genflow_awaitfor_cond__dynamic_call');
  yield a;
  yield b;
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:109:15 CtxDynI.m');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__dynamic_call(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> flow_awaitfor_cond__dynamic_call() async {
  p('fixture.dart:126:14 flow_awaitfor_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__dynamic_fn(int a, int b) async* {
  p('fixture.dart:134:13 genflow_awaitfor_cond__dynamic_fn');
  yield a;
  yield b;
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:140:13 ctxDynFnI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__dynamic_fn(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_cond__dynamic_fn() async {
  p('fixture.dart:156:14 flow_awaitfor_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__fn_apply(int a, int b) async* {
  p('fixture.dart:164:13 genflow_awaitfor_cond__fn_apply');
  yield a;
  yield b;
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:170:13 ctxApplyI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__fn_apply(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_cond__fn_apply() async {
  p('fixture.dart:186:14 flow_awaitfor_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

Stream<int> genctrl_1__dynamic_call(int a, int b) async* {
  p('fixture.dart:193:13 genctrl_1__dynamic_call');
  yield a;
  yield b;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:200:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__dynamic_call(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:217:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__dynamic_fn(int a, int b) async* {
  p('fixture.dart:225:13 genctrl_1__dynamic_fn');
  yield a;
  yield b;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:231:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__dynamic_fn(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:247:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__fn_apply(int a, int b) async* {
  p('fixture.dart:255:13 genctrl_1__fn_apply');
  yield a;
  yield b;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:261:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__fn_apply(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:277:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__dynamic_call': flow_awaitfor_first__dynamic_call, 'flow_awaitfor_first__dynamic_fn': flow_awaitfor_first__dynamic_fn, 'flow_awaitfor_first__fn_apply': flow_awaitfor_first__fn_apply, 'flow_awaitfor_cond__dynamic_call': flow_awaitfor_cond__dynamic_call, 'flow_awaitfor_cond__dynamic_fn': flow_awaitfor_cond__dynamic_fn, 'flow_awaitfor_cond__fn_apply': flow_awaitfor_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
