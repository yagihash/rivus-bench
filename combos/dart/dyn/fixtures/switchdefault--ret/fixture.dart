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
    var x = 0;
    final u = 30;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = 20;
    }
    return x;
  }
}

Future<void> flow_default_case__dynamic_call() async {
  p('fixture.dart:28:14 flow_default_case__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxDynFnE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  return x;
}

Future<void> flow_default_case__dynamic_fn() async {
  p('fixture.dart:51:14 flow_default_case__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxApplyE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  return x;
}

Future<void> flow_default_case__fn_apply() async {
  p('fixture.dart:74:14 flow_default_case__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:82:15 CtxDynC.m');
    var x = 0;
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = 10;
        break;
      default:
        x = 20;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:98:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:106:13 ctxDynFnC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:121:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:129:13 ctxApplyC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:144:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case__dynamic_call': flow_default_case__dynamic_call, 'flow_default_case__dynamic_fn': flow_default_case__dynamic_fn, 'flow_default_case__fn_apply': flow_default_case__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
