import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on__dynamic_call {
  int core(int v) {
    p('fixture.dart:12:7 Boflow_mixin_on__dynamic_call.core');
    return v;
  }
}

mixin Rcflow_mixin_on__dynamic_call on Boflow_mixin_on__dynamic_call {
  int reach(int v) {
    p('fixture.dart:19:7 Rcflow_mixin_on__dynamic_call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__dynamic_call extends Boflow_mixin_on__dynamic_call with Rcflow_mixin_on__dynamic_call {}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:28:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__dynamic_call();
    final r = h.reach(a);
    sink(r);
  }
}

Future<void> flow_mixin_on__dynamic_call() async {
  p('fixture.dart:38:14 flow_mixin_on__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Boflow_mixin_on__dynamic_fn {
  int core(int v) {
    p('fixture.dart:46:7 Boflow_mixin_on__dynamic_fn.core');
    return v;
  }
}

mixin Rcflow_mixin_on__dynamic_fn on Boflow_mixin_on__dynamic_fn {
  int reach(int v) {
    p('fixture.dart:53:7 Rcflow_mixin_on__dynamic_fn.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__dynamic_fn extends Boflow_mixin_on__dynamic_fn with Rcflow_mixin_on__dynamic_fn {}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__dynamic_fn();
  final r = h.reach(a);
  sink(r);
}

Future<void> flow_mixin_on__dynamic_fn() async {
  p('fixture.dart:70:14 flow_mixin_on__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Boflow_mixin_on__fn_apply {
  int core(int v) {
    p('fixture.dart:78:7 Boflow_mixin_on__fn_apply.core');
    return v;
  }
}

mixin Rcflow_mixin_on__fn_apply on Boflow_mixin_on__fn_apply {
  int reach(int v) {
    p('fixture.dart:85:7 Rcflow_mixin_on__fn_apply.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__fn_apply extends Boflow_mixin_on__fn_apply with Rcflow_mixin_on__fn_apply {}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:93:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__fn_apply();
  final r = h.reach(a);
  sink(r);
}

Future<void> flow_mixin_on__fn_apply() async {
  p('fixture.dart:102:14 flow_mixin_on__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Boctrl_1__dynamic_call {
  int core(int v) {
    p('fixture.dart:109:7 Boctrl_1__dynamic_call.core');
    return v;
  }
}

mixin Rcctrl_1__dynamic_call on Boctrl_1__dynamic_call {
  int reach(int v) {
    p('fixture.dart:116:7 Rcctrl_1__dynamic_call.reach');
    return core(v);
  }
}

class Hoctrl_1__dynamic_call extends Boctrl_1__dynamic_call with Rcctrl_1__dynamic_call {}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:125:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__dynamic_call();
    final r = h.reach(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:135:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Boctrl_1__dynamic_fn {
  int core(int v) {
    p('fixture.dart:143:7 Boctrl_1__dynamic_fn.core');
    return v;
  }
}

mixin Rcctrl_1__dynamic_fn on Boctrl_1__dynamic_fn {
  int reach(int v) {
    p('fixture.dart:150:7 Rcctrl_1__dynamic_fn.reach');
    return core(v);
  }
}

class Hoctrl_1__dynamic_fn extends Boctrl_1__dynamic_fn with Rcctrl_1__dynamic_fn {}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:158:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__dynamic_fn();
  final r = h.reach(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:167:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Boctrl_1__fn_apply {
  int core(int v) {
    p('fixture.dart:175:7 Boctrl_1__fn_apply.core');
    return v;
  }
}

mixin Rcctrl_1__fn_apply on Boctrl_1__fn_apply {
  int reach(int v) {
    p('fixture.dart:182:7 Rcctrl_1__fn_apply.reach');
    return core(v);
  }
}

class Hoctrl_1__fn_apply extends Boctrl_1__fn_apply with Rcctrl_1__fn_apply {}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:190:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__fn_apply();
  final r = h.reach(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:199:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Boflow_mixin_on_string__dynamic_call {
  String core(String v) {
    p('fixture.dart:206:10 Boflow_mixin_on_string__dynamic_call.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__dynamic_call on Boflow_mixin_on_string__dynamic_call {
  String reach(String v) {
    p('fixture.dart:213:10 Rcflow_mixin_on_string__dynamic_call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__dynamic_call extends Boflow_mixin_on_string__dynamic_call with Rcflow_mixin_on_string__dynamic_call {}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:222:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final h = Hoflow_mixin_on_string__dynamic_call();
    final r = h.reach(a);
    sinkString(r);
  }
}

Future<void> flow_mixin_on_string__dynamic_call() async {
  p('fixture.dart:232:14 flow_mixin_on_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Boflow_mixin_on_string__dynamic_fn {
  String core(String v) {
    p('fixture.dart:240:10 Boflow_mixin_on_string__dynamic_fn.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__dynamic_fn on Boflow_mixin_on_string__dynamic_fn {
  String reach(String v) {
    p('fixture.dart:247:10 Rcflow_mixin_on_string__dynamic_fn.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__dynamic_fn extends Boflow_mixin_on_string__dynamic_fn with Rcflow_mixin_on_string__dynamic_fn {}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__dynamic_fn();
  final r = h.reach(a);
  sinkString(r);
}

Future<void> flow_mixin_on_string__dynamic_fn() async {
  p('fixture.dart:264:14 flow_mixin_on_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Boflow_mixin_on_string__fn_apply {
  String core(String v) {
    p('fixture.dart:272:10 Boflow_mixin_on_string__fn_apply.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__fn_apply on Boflow_mixin_on_string__fn_apply {
  String reach(String v) {
    p('fixture.dart:279:10 Rcflow_mixin_on_string__fn_apply.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__fn_apply extends Boflow_mixin_on_string__fn_apply with Rcflow_mixin_on_string__fn_apply {}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:287:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__fn_apply();
  final r = h.reach(a);
  sinkString(r);
}

Future<void> flow_mixin_on_string__fn_apply() async {
  p('fixture.dart:296:14 flow_mixin_on_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Boctrl_2__dynamic_call {
  String core(String v) {
    p('fixture.dart:303:10 Boctrl_2__dynamic_call.core');
    return v;
  }
}

mixin Rcctrl_2__dynamic_call on Boctrl_2__dynamic_call {
  String reach(String v) {
    p('fixture.dart:310:10 Rcctrl_2__dynamic_call.reach');
    return core(v);
  }
}

class Hoctrl_2__dynamic_call extends Boctrl_2__dynamic_call with Rcctrl_2__dynamic_call {}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:319:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final h = Hoctrl_2__dynamic_call();
    final r = h.reach(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:329:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Boctrl_2__dynamic_fn {
  String core(String v) {
    p('fixture.dart:337:10 Boctrl_2__dynamic_fn.core');
    return v;
  }
}

mixin Rcctrl_2__dynamic_fn on Boctrl_2__dynamic_fn {
  String reach(String v) {
    p('fixture.dart:344:10 Rcctrl_2__dynamic_fn.reach');
    return core(v);
  }
}

class Hoctrl_2__dynamic_fn extends Boctrl_2__dynamic_fn with Rcctrl_2__dynamic_fn {}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:352:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__dynamic_fn();
  final r = h.reach(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:361:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Boctrl_2__fn_apply {
  String core(String v) {
    p('fixture.dart:369:10 Boctrl_2__fn_apply.core');
    return v;
  }
}

mixin Rcctrl_2__fn_apply on Boctrl_2__fn_apply {
  String reach(String v) {
    p('fixture.dart:376:10 Rcctrl_2__fn_apply.reach');
    return core(v);
  }
}

class Hoctrl_2__fn_apply extends Boctrl_2__fn_apply with Rcctrl_2__fn_apply {}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:384:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__fn_apply();
  final r = h.reach(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:393:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__dynamic_call': flow_mixin_on__dynamic_call, 'flow_mixin_on__dynamic_fn': flow_mixin_on__dynamic_fn, 'flow_mixin_on__fn_apply': flow_mixin_on__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_mixin_on_string__dynamic_call': flow_mixin_on_string__dynamic_call, 'flow_mixin_on_string__dynamic_fn': flow_mixin_on_string__dynamic_fn, 'flow_mixin_on_string__fn_apply': flow_mixin_on_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
