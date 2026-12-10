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
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = ctxSrc;
      n++;
    }
    return x;
  }
}

Future<void> flow_forempty_body__dynamic_call() async {
  p('fixture.dart:29:14 flow_forempty_body__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:37:13 ctxDynFnE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  return x;
}

Future<void> flow_forempty_body__dynamic_fn() async {
  p('fixture.dart:53:14 flow_forempty_body__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:61:13 ctxApplyE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  return x;
}

Future<void> flow_forempty_body__fn_apply() async {
  p('fixture.dart:77:14 flow_forempty_body__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:85:15 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
    }
    return x;
  }
}

Future<void> flow_forempty_cond__dynamic_call() async {
  p('fixture.dart:102:14 flow_forempty_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:110:13 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  return x;
}

Future<void> flow_forempty_cond__dynamic_fn() async {
  p('fixture.dart:126:14 flow_forempty_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:134:13 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  return x;
}

Future<void> flow_forempty_cond__fn_apply() async {
  p('fixture.dart:150:14 flow_forempty_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:158:15 CtxDynC.m');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    for (;;) {
      if (n >= 2 || c < 0 || !d()) {
        break;
      }
      x = 20;
      n++;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:175:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxDynFnC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:199:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxApplyC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:223:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forempty_body__dynamic_call': flow_forempty_body__dynamic_call, 'flow_forempty_body__dynamic_fn': flow_forempty_body__dynamic_fn, 'flow_forempty_body__fn_apply': flow_forempty_body__fn_apply, 'flow_forempty_cond__dynamic_call': flow_forempty_cond__dynamic_call, 'flow_forempty_cond__dynamic_fn': flow_forempty_cond__dynamic_fn, 'flow_forempty_cond__fn_apply': flow_forempty_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
