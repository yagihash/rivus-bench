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
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

Future<void> flow_switch_a__dynamic_call() async {
  p('fixture.dart:30:14 flow_switch_a__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxDynFnE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__dynamic_fn() async {
  p('fixture.dart:55:14 flow_switch_a__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:63:13 ctxApplyE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__fn_apply() async {
  p('fixture.dart:80:14 flow_switch_a__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:88:15 CtxDynI.m');
    int x;
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

Future<void> flow_switch_scrutinee__dynamic_call() async {
  p('fixture.dart:106:14 flow_switch_scrutinee__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:114:13 ctxDynFnI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__dynamic_fn() async {
  p('fixture.dart:131:14 flow_switch_scrutinee__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:139:13 ctxApplyI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__fn_apply() async {
  p('fixture.dart:156:14 flow_switch_scrutinee__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:164:15 CtxDynC.m');
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:182:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:190:13 ctxDynFnC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:207:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxApplyC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:232:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_switch_a__dynamic_call': flow_switch_a__dynamic_call, 'flow_switch_a__dynamic_fn': flow_switch_a__dynamic_fn, 'flow_switch_a__fn_apply': flow_switch_a__fn_apply, 'flow_switch_scrutinee__dynamic_call': flow_switch_scrutinee__dynamic_call, 'flow_switch_scrutinee__dynamic_fn': flow_switch_scrutinee__dynamic_fn, 'flow_switch_scrutinee__fn_apply': flow_switch_scrutinee__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
