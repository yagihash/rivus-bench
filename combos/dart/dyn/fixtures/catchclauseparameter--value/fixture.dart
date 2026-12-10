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
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

Future<void> flow_catch_param_value__dynamic_call() async {
  p('fixture.dart:25:14 flow_catch_param_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxDynFnE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> flow_catch_param_value__dynamic_fn() async {
  p('fixture.dart:44:14 flow_catch_param_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxApplyE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> flow_catch_param_value__fn_apply() async {
  p('fixture.dart:63:14 flow_catch_param_value__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:70:16 CtxDynC.m');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:83:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxDynFnC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:109:14 ctxApplyC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:121:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:128:16 CtxDynSE.m');
    final u = "c30";
    var x = "c20";
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

Future<void> flow_catch_param_value_string__dynamic_call() async {
  p('fixture.dart:141:14 flow_catch_param_value_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> flow_catch_param_value_string__dynamic_fn() async {
  p('fixture.dart:160:14 flow_catch_param_value_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxApplySE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> flow_catch_param_value_string__fn_apply() async {
  p('fixture.dart:179:14 flow_catch_param_value_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:186:16 CtxDynSC.m');
    final u = "c30";
    var x = ctxSrc;
    try {
      throw "c10";
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:199:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:206:14 ctxDynFnSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:218:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:237:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value__dynamic_call': flow_catch_param_value__dynamic_call, 'flow_catch_param_value__dynamic_fn': flow_catch_param_value__dynamic_fn, 'flow_catch_param_value__fn_apply': flow_catch_param_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_catch_param_value_string__dynamic_call': flow_catch_param_value_string__dynamic_call, 'flow_catch_param_value_string__dynamic_fn': flow_catch_param_value_string__dynamic_fn, 'flow_catch_param_value_string__fn_apply': flow_catch_param_value_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
