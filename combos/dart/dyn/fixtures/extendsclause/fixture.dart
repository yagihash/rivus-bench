import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Upflow_extends_inherited_field__dynamic_call.take');
    return s;
  }
}
class Downflow_extends_inherited_field__dynamic_call extends Upflow_extends_inherited_field__dynamic_call {}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:21:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__dynamic_call();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

Future<void> flow_extends_inherited_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_extends_inherited_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Upflow_extends_inherited_field__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:41:7 Upflow_extends_inherited_field__dynamic_fn.take');
    return s;
  }
}
class Downflow_extends_inherited_field__dynamic_fn extends Upflow_extends_inherited_field__dynamic_fn {}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__dynamic_fn();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__dynamic_fn() async {
  p('fixture.dart:58:14 flow_extends_inherited_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Upflow_extends_inherited_field__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:67:7 Upflow_extends_inherited_field__fn_apply.take');
    return s;
  }
}
class Downflow_extends_inherited_field__fn_apply extends Upflow_extends_inherited_field__fn_apply {}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:74:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__fn_apply();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__fn_apply() async {
  p('fixture.dart:84:14 flow_extends_inherited_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Upctrl_1__dynamic_call {
  int s = 0;
  int take() {
    p('fixture.dart:92:7 Upctrl_1__dynamic_call.take');
    return s;
  }
}
class Downctrl_1__dynamic_call extends Upctrl_1__dynamic_call {}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:100:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__dynamic_call();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Upctrl_1__dynamic_fn {
  int s = 0;
  int take() {
    p('fixture.dart:120:7 Upctrl_1__dynamic_fn.take');
    return s;
  }
}
class Downctrl_1__dynamic_fn extends Upctrl_1__dynamic_fn {}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:127:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__dynamic_fn();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Upctrl_1__fn_apply {
  int s = 0;
  int take() {
    p('fixture.dart:146:7 Upctrl_1__fn_apply.take');
    return s;
  }
}
class Downctrl_1__fn_apply extends Upctrl_1__fn_apply {}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__fn_apply();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Upflow_extends_inherited_field_string__dynamic_call {
  String s = "";
  String take() {
    p('fixture.dart:171:10 Upflow_extends_inherited_field_string__dynamic_call.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__dynamic_call extends Upflow_extends_inherited_field_string__dynamic_call {}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:179:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_extends_inherited_field_string__dynamic_call();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

Future<void> flow_extends_inherited_field_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_extends_inherited_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Upflow_extends_inherited_field_string__dynamic_fn {
  String s = "";
  String take() {
    p('fixture.dart:199:10 Upflow_extends_inherited_field_string__dynamic_fn.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__dynamic_fn extends Upflow_extends_inherited_field_string__dynamic_fn {}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__dynamic_fn();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_extends_inherited_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Upflow_extends_inherited_field_string__fn_apply {
  String s = "";
  String take() {
    p('fixture.dart:225:10 Upflow_extends_inherited_field_string__fn_apply.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__fn_apply extends Upflow_extends_inherited_field_string__fn_apply {}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:232:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__fn_apply();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__fn_apply() async {
  p('fixture.dart:242:14 flow_extends_inherited_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Upctrl_2__dynamic_call {
  String s = "";
  String take() {
    p('fixture.dart:250:10 Upctrl_2__dynamic_call.take');
    return s;
  }
}
class Downctrl_2__dynamic_call extends Upctrl_2__dynamic_call {}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:258:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__dynamic_call();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Upctrl_2__dynamic_fn {
  String s = "";
  String take() {
    p('fixture.dart:278:10 Upctrl_2__dynamic_fn.take');
    return s;
  }
}
class Downctrl_2__dynamic_fn extends Upctrl_2__dynamic_fn {}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:285:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__dynamic_fn();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Upctrl_2__fn_apply {
  String s = "";
  String take() {
    p('fixture.dart:304:10 Upctrl_2__fn_apply.take');
    return s;
  }
}
class Downctrl_2__fn_apply extends Upctrl_2__fn_apply {}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:311:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__fn_apply();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__dynamic_call': flow_extends_inherited_field__dynamic_call, 'flow_extends_inherited_field__dynamic_fn': flow_extends_inherited_field__dynamic_fn, 'flow_extends_inherited_field__fn_apply': flow_extends_inherited_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_extends_inherited_field_string__dynamic_call': flow_extends_inherited_field_string__dynamic_call, 'flow_extends_inherited_field_string__dynamic_fn': flow_extends_inherited_field_string__dynamic_fn, 'flow_extends_inherited_field_string__fn_apply': flow_extends_inherited_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
