import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__dynamic_call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:13:7 Stflow_setter_arg_field__dynamic_call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:17:11 Stflow_setter_arg_field__dynamic_call.s');
    return _s;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:24:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__dynamic_call();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

Future<void> flow_setter_arg_field__dynamic_call() async {
  p('fixture.dart:35:14 flow_setter_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Stflow_setter_arg_field__dynamic_fn {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:44:7 Stflow_setter_arg_field__dynamic_fn.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:48:11 Stflow_setter_arg_field__dynamic_fn.s');
    return _s;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__dynamic_fn();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> flow_setter_arg_field__dynamic_fn() async {
  p('fixture.dart:64:14 flow_setter_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Stflow_setter_arg_field__fn_apply {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:73:7 Stflow_setter_arg_field__fn_apply.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:77:11 Stflow_setter_arg_field__fn_apply.s');
    return _s;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:83:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__fn_apply();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> flow_setter_arg_field__fn_apply() async {
  p('fixture.dart:93:14 flow_setter_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Stctrl_1__dynamic_call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:101:7 Stctrl_1__dynamic_call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:105:11 Stctrl_1__dynamic_call.s');
    return _s;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:112:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__dynamic_call();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:123:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Stctrl_1__dynamic_fn {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:132:7 Stctrl_1__dynamic_fn.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:136:11 Stctrl_1__dynamic_fn.s');
    return _s;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:142:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__dynamic_fn();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:152:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Stctrl_1__fn_apply {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:161:7 Stctrl_1__fn_apply.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:165:11 Stctrl_1__fn_apply.s');
    return _s;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:171:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__fn_apply();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:181:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Stflow_setter_arg_field_string__dynamic_call {
  String _s = "";
  set s(String v) {
    p('fixture.dart:189:7 Stflow_setter_arg_field_string__dynamic_call.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:193:14 Stflow_setter_arg_field_string__dynamic_call.s');
    return _s;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Stflow_setter_arg_field_string__dynamic_call();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

Future<void> flow_setter_arg_field_string__dynamic_call() async {
  p('fixture.dart:211:14 flow_setter_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Stflow_setter_arg_field_string__dynamic_fn {
  String _s = "";
  set s(String v) {
    p('fixture.dart:220:7 Stflow_setter_arg_field_string__dynamic_fn.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:224:14 Stflow_setter_arg_field_string__dynamic_fn.s');
    return _s;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:230:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__dynamic_fn();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> flow_setter_arg_field_string__dynamic_fn() async {
  p('fixture.dart:240:14 flow_setter_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Stflow_setter_arg_field_string__fn_apply {
  String _s = "";
  set s(String v) {
    p('fixture.dart:249:7 Stflow_setter_arg_field_string__fn_apply.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:253:14 Stflow_setter_arg_field_string__fn_apply.s');
    return _s;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:259:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__fn_apply();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> flow_setter_arg_field_string__fn_apply() async {
  p('fixture.dart:269:14 flow_setter_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Stctrl_2__dynamic_call {
  String _s = "";
  set s(String v) {
    p('fixture.dart:277:7 Stctrl_2__dynamic_call.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:281:14 Stctrl_2__dynamic_call.s');
    return _s;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:288:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Stctrl_2__dynamic_call();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:299:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Stctrl_2__dynamic_fn {
  String _s = "";
  set s(String v) {
    p('fixture.dart:308:7 Stctrl_2__dynamic_fn.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:312:14 Stctrl_2__dynamic_fn.s');
    return _s;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:318:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__dynamic_fn();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:328:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Stctrl_2__fn_apply {
  String _s = "";
  set s(String v) {
    p('fixture.dart:337:7 Stctrl_2__fn_apply.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:341:14 Stctrl_2__fn_apply.s');
    return _s;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__fn_apply();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:357:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__dynamic_call': flow_setter_arg_field__dynamic_call, 'flow_setter_arg_field__dynamic_fn': flow_setter_arg_field__dynamic_fn, 'flow_setter_arg_field__fn_apply': flow_setter_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_setter_arg_field_string__dynamic_call': flow_setter_arg_field_string__dynamic_call, 'flow_setter_arg_field_string__dynamic_fn': flow_setter_arg_field_string__dynamic_fn, 'flow_setter_arg_field_string__fn_apply': flow_setter_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
