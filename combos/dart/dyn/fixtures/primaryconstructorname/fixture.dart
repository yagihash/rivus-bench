import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__dynamic_call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:14:3 Rnflow_named_primary_field__dynamic_call.make');
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:20:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__dynamic_call.make(a).x;
    sink(r);
  }
}

Future<void> flow_named_primary_field__dynamic_call() async {
  p('fixture.dart:29:14 flow_named_primary_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Rnflow_named_primary_field__dynamic_fn.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:39:3 Rnflow_named_primary_field__dynamic_fn.make');
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__dynamic_fn.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__dynamic_fn() async {
  p('fixture.dart:52:14 flow_named_primary_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Rnflow_named_primary_field__fn_apply.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:62:3 Rnflow_named_primary_field__fn_apply.make');
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__fn_apply.make(a).x;
  sink(r);
}

Future<void> flow_named_primary_field__fn_apply() async {
  p('fixture.dart:75:14 flow_named_primary_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Rnctrl_1__dynamic_call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:84:3 Rnctrl_1__dynamic_call.make');
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:90:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__dynamic_call.make(a).x;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Rnctrl_1__dynamic_fn.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:109:3 Rnctrl_1__dynamic_fn.make');
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__dynamic_fn.make(a).x;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Rnctrl_1__fn_apply.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:132:3 Rnctrl_1__fn_apply.make');
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__fn_apply.make(a).x;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Rnflow_named_primary_field_string__dynamic_call.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:154:3 Rnflow_named_primary_field_string__dynamic_call.make');
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:160:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Rnflow_named_primary_field_string__dynamic_call.make(a).x;
    sinkString(r);
  }
}

Future<void> flow_named_primary_field_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_named_primary_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Rnflow_named_primary_field_string__dynamic_fn.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:179:3 Rnflow_named_primary_field_string__dynamic_fn.make');
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:184:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__dynamic_fn.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_named_primary_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Rnflow_named_primary_field_string__fn_apply.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:202:3 Rnflow_named_primary_field_string__fn_apply.make');
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:207:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__fn_apply.make(a).x;
  sinkString(r);
}

Future<void> flow_named_primary_field_string__fn_apply() async {
  p('fixture.dart:215:14 flow_named_primary_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Rnctrl_2__dynamic_call.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:224:3 Rnctrl_2__dynamic_call.make');
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:230:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Rnctrl_2__dynamic_call.make(a).x;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Rnctrl_2__dynamic_fn.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:249:3 Rnctrl_2__dynamic_fn.make');
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:254:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__dynamic_fn.make(a).x;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Rnctrl_2__fn_apply.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:272:3 Rnctrl_2__fn_apply.make');
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:277:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__fn_apply.make(a).x;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__dynamic_call': flow_named_primary_field__dynamic_call, 'flow_named_primary_field__dynamic_fn': flow_named_primary_field__dynamic_fn, 'flow_named_primary_field__fn_apply': flow_named_primary_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_named_primary_field_string__dynamic_call': flow_named_primary_field_string__dynamic_call, 'flow_named_primary_field_string__dynamic_fn': flow_named_primary_field_string__dynamic_fn, 'flow_named_primary_field_string__fn_apply': flow_named_primary_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
