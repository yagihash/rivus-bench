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
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  }
}

Future<void> flow_list_earlier_declarator__dynamic_call() async {
  p('fixture.dart:20:14 flow_list_earlier_declarator__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:27:14 ctxDynFnE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__dynamic_fn() async {
  p('fixture.dart:34:14 flow_list_earlier_declarator__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxApplyE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__fn_apply() async {
  p('fixture.dart:48:14 flow_list_earlier_declarator__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:55:16 CtxDynC.m');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:63:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:70:14 ctxDynFnC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:77:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:84:14 ctxApplyC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:91:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:98:16 CtxDynSE.m');
    final u = "c30";
    var x = ctxSrc, y = x + "c20";
    sinkString(y);
  }
}

Future<void> flow_list_earlier_declarator_string__dynamic_call() async {
  p('fixture.dart:106:14 flow_list_earlier_declarator_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:113:14 ctxDynFnSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__dynamic_fn() async {
  p('fixture.dart:120:14 flow_list_earlier_declarator_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:127:14 ctxApplySE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__fn_apply() async {
  p('fixture.dart:134:14 flow_list_earlier_declarator_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:141:16 CtxDynSC.m');
    final u = ctxSrc;
    var x = "c10", y = x + "c20";
    sinkString(y);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:149:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:156:14 ctxDynFnSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:163:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:170:14 ctxApplySC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:177:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__dynamic_call': flow_list_earlier_declarator__dynamic_call, 'flow_list_earlier_declarator__dynamic_fn': flow_list_earlier_declarator__dynamic_fn, 'flow_list_earlier_declarator__fn_apply': flow_list_earlier_declarator__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_list_earlier_declarator_string__dynamic_call': flow_list_earlier_declarator_string__dynamic_call, 'flow_list_earlier_declarator_string__dynamic_fn': flow_list_earlier_declarator_string__dynamic_fn, 'flow_list_earlier_declarator_string__fn_apply': flow_list_earlier_declarator_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
