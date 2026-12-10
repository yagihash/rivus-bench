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
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

Future<void> flow_guarded_bind__dynamic_call() async {
  p('fixture.dart:27:14 flow_guarded_bind__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:35:13 ctxDynFnE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

Future<void> flow_guarded_bind__dynamic_fn() async {
  p('fixture.dart:49:14 flow_guarded_bind__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxApplyE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

Future<void> flow_guarded_bind__fn_apply() async {
  p('fixture.dart:71:14 flow_guarded_bind__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:79:15 CtxDynC.m');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:94:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:102:13 ctxDynFnC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:13 ctxApplyC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__dynamic_call': flow_guarded_bind__dynamic_call, 'flow_guarded_bind__dynamic_fn': flow_guarded_bind__dynamic_fn, 'flow_guarded_bind__fn_apply': flow_guarded_bind__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
