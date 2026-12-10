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
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    return r;
  }
}

Future<void> flow_andpat_then__dynamic_call() async {
  p('fixture.dart:24:14 flow_andpat_then__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:13 ctxDynFnE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  return r;
}

Future<void> flow_andpat_then__dynamic_fn() async {
  p('fixture.dart:43:14 flow_andpat_then__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxApplyE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  return r;
}

Future<void> flow_andpat_then__fn_apply() async {
  p('fixture.dart:62:14 flow_andpat_then__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:70:15 CtxDynI.m');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    return r;
  }
}

Future<void> flow_andpat_decide__dynamic_call() async {
  p('fixture.dart:82:14 flow_andpat_decide__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:90:13 ctxDynFnI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  return r;
}

Future<void> flow_andpat_decide__dynamic_fn() async {
  p('fixture.dart:101:14 flow_andpat_decide__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:109:13 ctxApplyI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  return r;
}

Future<void> flow_andpat_decide__fn_apply() async {
  p('fixture.dart:120:14 flow_andpat_decide__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:128:15 CtxDynC.m');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:140:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:148:13 ctxDynFnC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:159:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:167:13 ctxApplyC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:178:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_andpat_then__dynamic_call': flow_andpat_then__dynamic_call, 'flow_andpat_then__dynamic_fn': flow_andpat_then__dynamic_fn, 'flow_andpat_then__fn_apply': flow_andpat_then__fn_apply, 'flow_andpat_decide__dynamic_call': flow_andpat_decide__dynamic_call, 'flow_andpat_decide__dynamic_fn': flow_andpat_decide__dynamic_fn, 'flow_andpat_decide__fn_apply': flow_andpat_decide__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
