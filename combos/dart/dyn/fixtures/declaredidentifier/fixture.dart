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
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_declared_element__dynamic_call() async {
  p('fixture.dart:24:14 flow_declared_element__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:31:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> flow_declared_element__dynamic_fn() async {
  p('fixture.dart:42:14 flow_declared_element__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:49:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> flow_declared_element__fn_apply() async {
  p('fixture.dart:60:14 flow_declared_element__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:67:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:79:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:86:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:97:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:104:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:115:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:122:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in [a]) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_declared_element_string__dynamic_call() async {
  p('fixture.dart:134:14 flow_declared_element_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:141:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_declared_element_string__dynamic_fn() async {
  p('fixture.dart:152:14 flow_declared_element_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:159:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_declared_element_string__fn_apply() async {
  p('fixture.dart:170:14 flow_declared_element_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:177:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in [a]) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:189:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:196:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:207:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:214:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:225:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declared_element__dynamic_call': flow_declared_element__dynamic_call, 'flow_declared_element__dynamic_fn': flow_declared_element__dynamic_fn, 'flow_declared_element__fn_apply': flow_declared_element__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_declared_element_string__dynamic_call': flow_declared_element_string__dynamic_call, 'flow_declared_element_string__dynamic_fn': flow_declared_element_string__dynamic_fn, 'flow_declared_element_string__fn_apply': flow_declared_element_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
