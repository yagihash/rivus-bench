import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
    var x = ctxSrc, y = 20;
    sink(x);
  }
}

Future<void> flow_declarator_initializer__dynamic_call() async {
  p('fixture.dart:19:14 flow_declarator_initializer__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxDynFnE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__dynamic_fn() async {
  p('fixture.dart:32:14 flow_declarator_initializer__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxApplyE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__fn_apply() async {
  p('fixture.dart:45:14 flow_declarator_initializer__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:52:16 CtxDynC.m');
    var x = 10, y = ctxSrc;
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:59:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:66:14 ctxDynFnC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:72:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:79:14 ctxApplyC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:85:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:92:16 CtxDynSE.m');
    var x = ctxSrc, y = "c20";
    sinkString(x);
  }
}

Future<void> flow_declarator_initializer_string__dynamic_call() async {
  p('fixture.dart:99:14 flow_declarator_initializer_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:106:14 ctxDynFnSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__dynamic_fn() async {
  p('fixture.dart:112:14 flow_declarator_initializer_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:119:14 ctxApplySE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__fn_apply() async {
  p('fixture.dart:125:14 flow_declarator_initializer_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:132:16 CtxDynSC.m');
    var x = "c10", y = ctxSrc;
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:139:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:146:14 ctxDynFnSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:152:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:159:14 ctxApplySC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:165:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__dynamic_call': flow_declarator_initializer__dynamic_call, 'flow_declarator_initializer__dynamic_fn': flow_declarator_initializer__dynamic_fn, 'flow_declarator_initializer__fn_apply': flow_declarator_initializer__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_declarator_initializer_string__dynamic_call': flow_declarator_initializer_string__dynamic_call, 'flow_declarator_initializer_string__dynamic_fn': flow_declarator_initializer_string__dynamic_fn, 'flow_declarator_initializer_string__fn_apply': flow_declarator_initializer_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
