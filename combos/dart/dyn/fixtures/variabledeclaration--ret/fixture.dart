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
    var x = ctxSrc, y = 20;
    return x;
  }
}

Future<void> flow_declarator_initializer__dynamic_call() async {
  p('fixture.dart:19:14 flow_declarator_initializer__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxDynFnE');
  var x = ctxSrc, y = 20;
  return x;
}

Future<void> flow_declarator_initializer__dynamic_fn() async {
  p('fixture.dart:33:14 flow_declarator_initializer__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxApplyE');
  var x = ctxSrc, y = 20;
  return x;
}

Future<void> flow_declarator_initializer__fn_apply() async {
  p('fixture.dart:47:14 flow_declarator_initializer__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:55:15 CtxDynC.m');
    var x = 10, y = ctxSrc;
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:62:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:70:13 ctxDynFnC');
  var x = 10, y = ctxSrc;
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:76:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:84:13 ctxApplyC');
  var x = 10, y = ctxSrc;
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:90:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__dynamic_call': flow_declarator_initializer__dynamic_call, 'flow_declarator_initializer__dynamic_fn': flow_declarator_initializer__dynamic_fn, 'flow_declarator_initializer__fn_apply': flow_declarator_initializer__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
