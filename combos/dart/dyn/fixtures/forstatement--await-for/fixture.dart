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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:18:16 CtxDynE.m');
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
    sink(x);
  }
}

Future<void> flow_awaitfor_first__dynamic_call() async {
  p('fixture.dart:35:14 flow_awaitfor_first__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Stream<int> genflow_awaitfor_first__dynamic_fn(int a, int b) async* {
  p('fixture.dart:42:13 genflow_awaitfor_first__dynamic_fn');
  yield a;
  yield b;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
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
  sink(x);
}

Future<void> flow_awaitfor_first__dynamic_fn() async {
  p('fixture.dart:64:14 flow_awaitfor_first__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Stream<int> genflow_awaitfor_first__fn_apply(int a, int b) async* {
  p('fixture.dart:71:13 genflow_awaitfor_first__fn_apply');
  yield a;
  yield b;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:77:14 ctxApplyE');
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
  sink(x);
}

Future<void> flow_awaitfor_first__fn_apply() async {
  p('fixture.dart:93:14 flow_awaitfor_first__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

Stream<int> genflow_awaitfor_cond__dynamic_call(int a, int b) async* {
  p('fixture.dart:99:13 genflow_awaitfor_cond__dynamic_call');
  yield a;
  yield b;
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:106:16 CtxDynI.m');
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
    sink(x);
  }
}

Future<void> flow_awaitfor_cond__dynamic_call() async {
  p('fixture.dart:123:14 flow_awaitfor_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Stream<int> genflow_awaitfor_cond__dynamic_fn(int a, int b) async* {
  p('fixture.dart:130:13 genflow_awaitfor_cond__dynamic_fn');
  yield a;
  yield b;
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:136:14 ctxDynFnI');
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
  sink(x);
}

Future<void> flow_awaitfor_cond__dynamic_fn() async {
  p('fixture.dart:152:14 flow_awaitfor_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Stream<int> genflow_awaitfor_cond__fn_apply(int a, int b) async* {
  p('fixture.dart:159:13 genflow_awaitfor_cond__fn_apply');
  yield a;
  yield b;
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:165:14 ctxApplyI');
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
  sink(x);
}

Future<void> flow_awaitfor_cond__fn_apply() async {
  p('fixture.dart:181:14 flow_awaitfor_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

Stream<int> genctrl_1__dynamic_call(int a, int b) async* {
  p('fixture.dart:187:13 genctrl_1__dynamic_call');
  yield a;
  yield b;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:194:16 CtxDynC.m');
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
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:211:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Stream<int> genctrl_1__dynamic_fn(int a, int b) async* {
  p('fixture.dart:218:13 genctrl_1__dynamic_fn');
  yield a;
  yield b;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:224:14 ctxDynFnC');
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
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Stream<int> genctrl_1__fn_apply(int a, int b) async* {
  p('fixture.dart:247:13 genctrl_1__fn_apply');
  yield a;
  yield b;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:253:14 ctxApplyC');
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
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:269:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

Stream<String> genflow_awaitfor_first_string__dynamic_call(String a, String b) async* {
  p('fixture.dart:275:16 genflow_awaitfor_first_string__dynamic_call');
  yield a;
  yield b;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:282:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__dynamic_call(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> flow_awaitfor_first_string__dynamic_call() async {
  p('fixture.dart:299:14 flow_awaitfor_first_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Stream<String> genflow_awaitfor_first_string__dynamic_fn(String a, String b) async* {
  p('fixture.dart:306:16 genflow_awaitfor_first_string__dynamic_fn');
  yield a;
  yield b;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__dynamic_fn(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__dynamic_fn() async {
  p('fixture.dart:328:14 flow_awaitfor_first_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Stream<String> genflow_awaitfor_first_string__fn_apply(String a, String b) async* {
  p('fixture.dart:335:16 genflow_awaitfor_first_string__fn_apply');
  yield a;
  yield b;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:341:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__fn_apply(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__fn_apply() async {
  p('fixture.dart:357:14 flow_awaitfor_first_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

Stream<String> genctrl_2__dynamic_call(String a, String b) async* {
  p('fixture.dart:363:16 genctrl_2__dynamic_call');
  yield a;
  yield b;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:370:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__dynamic_call(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:387:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Stream<String> genctrl_2__dynamic_fn(String a, String b) async* {
  p('fixture.dart:394:16 genctrl_2__dynamic_fn');
  yield a;
  yield b;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:400:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__dynamic_fn(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:416:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Stream<String> genctrl_2__fn_apply(String a, String b) async* {
  p('fixture.dart:423:16 genctrl_2__fn_apply');
  yield a;
  yield b;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:429:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__fn_apply(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:445:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__dynamic_call': flow_awaitfor_first__dynamic_call, 'flow_awaitfor_first__dynamic_fn': flow_awaitfor_first__dynamic_fn, 'flow_awaitfor_first__fn_apply': flow_awaitfor_first__fn_apply, 'flow_awaitfor_cond__dynamic_call': flow_awaitfor_cond__dynamic_call, 'flow_awaitfor_cond__dynamic_fn': flow_awaitfor_cond__dynamic_fn, 'flow_awaitfor_cond__fn_apply': flow_awaitfor_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_awaitfor_first_string__dynamic_call': flow_awaitfor_first_string__dynamic_call, 'flow_awaitfor_first_string__dynamic_fn': flow_awaitfor_first_string__dynamic_fn, 'flow_awaitfor_first_string__fn_apply': flow_awaitfor_first_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
