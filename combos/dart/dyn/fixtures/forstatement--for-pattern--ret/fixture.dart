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
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

Future<void> flow_forpat_first__dynamic_call() async {
  p('fixture.dart:27:14 flow_forpat_first__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:35:13 ctxDynFnE');
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forpat_first__dynamic_fn() async {
  p('fixture.dart:49:14 flow_forpat_first__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxApplyE');
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forpat_first__fn_apply() async {
  p('fixture.dart:71:14 flow_forpat_first__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:79:15 CtxDynI.m');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

Future<void> flow_forpat_cond__dynamic_call() async {
  p('fixture.dart:94:14 flow_forpat_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:102:13 ctxDynFnI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forpat_cond__dynamic_fn() async {
  p('fixture.dart:116:14 flow_forpat_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:124:13 ctxApplyI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forpat_cond__fn_apply() async {
  p('fixture.dart:138:14 flow_forpat_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:146:15 CtxDynC.m');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:161:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:169:13 ctxDynFnC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:183:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:191:13 ctxApplyC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:205:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forpat_first__dynamic_call': flow_forpat_first__dynamic_call, 'flow_forpat_first__dynamic_fn': flow_forpat_first__dynamic_fn, 'flow_forpat_first__fn_apply': flow_forpat_first__fn_apply, 'flow_forpat_cond__dynamic_call': flow_forpat_cond__dynamic_call, 'flow_forpat_cond__dynamic_fn': flow_forpat_cond__dynamic_fn, 'flow_forpat_cond__fn_apply': flow_forpat_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
