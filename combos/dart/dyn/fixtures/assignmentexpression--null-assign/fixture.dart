import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:13:12 Fnflow_kept__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:17:7 Fnflow_kept__dynamic_call.n');
    _n = x;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:24:16 CtxDynE.m');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

Future<void> flow_kept__dynamic_call() async {
  p('fixture.dart:38:14 flow_kept__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fnflow_kept__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:47:12 Fnflow_kept__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:51:7 Fnflow_kept__dynamic_fn.n');
    _n = x;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxDynFnE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__dynamic_fn() async {
  p('fixture.dart:70:14 flow_kept__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fnflow_kept__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:79:12 Fnflow_kept__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:83:7 Fnflow_kept__fn_apply.n');
    _n = x;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:89:14 ctxApplyE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__fn_apply() async {
  p('fixture.dart:102:14 flow_kept__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fnflow_cond__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:110:12 Fnflow_cond__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:114:7 Fnflow_cond__dynamic_call.n');
    _n = x;
  }
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:121:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

Future<void> flow_cond__dynamic_call() async {
  p('fixture.dart:135:14 flow_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Fnflow_cond__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:144:12 Fnflow_cond__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:148:7 Fnflow_cond__dynamic_fn.n');
    _n = x;
  }
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:154:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__dynamic_fn() async {
  p('fixture.dart:167:14 flow_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Fnflow_cond__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:176:12 Fnflow_cond__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:180:7 Fnflow_cond__fn_apply.n');
    _n = x;
  }
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:186:14 ctxApplyI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__fn_apply() async {
  p('fixture.dart:199:14 flow_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Fnctrl_1__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:207:12 Fnctrl_1__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:211:7 Fnctrl_1__dynamic_call.n');
    _n = x;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:218:16 CtxDynC.m');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:232:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Fnctrl_1__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:241:12 Fnctrl_1__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:245:7 Fnctrl_1__dynamic_fn.n');
    _n = x;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:251:14 ctxDynFnC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:264:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Fnctrl_1__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:273:12 Fnctrl_1__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:277:7 Fnctrl_1__fn_apply.n');
    _n = x;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:283:14 ctxApplyC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:296:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fnflow_kept_string__dynamic_call {
  String? _n;
  String? get n {
    p('fixture.dart:304:15 Fnflow_kept_string__dynamic_call.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:308:7 Fnflow_kept_string__dynamic_call.n');
    _n = x;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:315:16 CtxDynSE.m');
    final c = 30;
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final o = Fnflow_kept_string__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

Future<void> flow_kept_string__dynamic_call() async {
  p('fixture.dart:329:14 flow_kept_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fnflow_kept_string__dynamic_fn {
  String? _n;
  String? get n {
    p('fixture.dart:338:15 Fnflow_kept_string__dynamic_fn.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:342:7 Fnflow_kept_string__dynamic_fn.n');
    _n = x;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:348:14 ctxDynFnSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__dynamic_fn() async {
  p('fixture.dart:361:14 flow_kept_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fnflow_kept_string__fn_apply {
  String? _n;
  String? get n {
    p('fixture.dart:370:15 Fnflow_kept_string__fn_apply.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:374:7 Fnflow_kept_string__fn_apply.n');
    _n = x;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:380:14 ctxApplySE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__fn_apply() async {
  p('fixture.dart:393:14 flow_kept_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fnctrl_2__dynamic_call {
  String? _n;
  String? get n {
    p('fixture.dart:401:15 Fnctrl_2__dynamic_call.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:405:7 Fnctrl_2__dynamic_call.n');
    _n = x;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:412:16 CtxDynSC.m');
    final c = 30;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fnctrl_2__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:426:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Fnctrl_2__dynamic_fn {
  String? _n;
  String? get n {
    p('fixture.dart:435:15 Fnctrl_2__dynamic_fn.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:439:7 Fnctrl_2__dynamic_fn.n');
    _n = x;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:445:14 ctxDynFnSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:458:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Fnctrl_2__fn_apply {
  String? _n;
  String? get n {
    p('fixture.dart:467:15 Fnctrl_2__fn_apply.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:471:7 Fnctrl_2__fn_apply.n');
    _n = x;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:477:14 ctxApplySC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:490:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__dynamic_call': flow_kept__dynamic_call, 'flow_kept__dynamic_fn': flow_kept__dynamic_fn, 'flow_kept__fn_apply': flow_kept__fn_apply, 'flow_cond__dynamic_call': flow_cond__dynamic_call, 'flow_cond__dynamic_fn': flow_cond__dynamic_fn, 'flow_cond__fn_apply': flow_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_kept_string__dynamic_call': flow_kept_string__dynamic_call, 'flow_kept_string__dynamic_fn': flow_kept_string__dynamic_fn, 'flow_kept_string__fn_apply': flow_kept_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
