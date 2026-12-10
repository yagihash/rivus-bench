import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__dynamic_call {
  int v = 0;
  Cellflow_this_field_chain__dynamic_call put(int x) {
    p('fixture.dart:13:43 Cellflow_this_field_chain__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:21:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

Future<void> flow_this_field_chain__dynamic_call() async {
  p('fixture.dart:32:14 flow_this_field_chain__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Cellflow_this_field_chain__dynamic_fn {
  int v = 0;
  Cellflow_this_field_chain__dynamic_fn put(int x) {
    p('fixture.dart:41:41 Cellflow_this_field_chain__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__dynamic_fn() async {
  p('fixture.dart:58:14 flow_this_field_chain__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Cellflow_this_field_chain__fn_apply {
  int v = 0;
  Cellflow_this_field_chain__fn_apply put(int x) {
    p('fixture.dart:67:39 Cellflow_this_field_chain__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:74:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__fn_apply() async {
  p('fixture.dart:84:14 flow_this_field_chain__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Cellctrl_1__dynamic_call {
  int v = 0;
  Cellctrl_1__dynamic_call put(int x) {
    p('fixture.dart:92:28 Cellctrl_1__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:100:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Cellctrl_1__dynamic_fn {
  int v = 0;
  Cellctrl_1__dynamic_fn put(int x) {
    p('fixture.dart:120:26 Cellctrl_1__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:127:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Cellctrl_1__fn_apply {
  int v = 0;
  Cellctrl_1__fn_apply put(int x) {
    p('fixture.dart:146:24 Cellctrl_1__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Cellflow_this_field_chain_string__dynamic_call {
  String v = "";
  Cellflow_this_field_chain_string__dynamic_call put(String x) {
    p('fixture.dart:171:50 Cellflow_this_field_chain_string__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:179:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

Future<void> flow_this_field_chain_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_this_field_chain_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Cellflow_this_field_chain_string__dynamic_fn {
  String v = "";
  Cellflow_this_field_chain_string__dynamic_fn put(String x) {
    p('fixture.dart:199:48 Cellflow_this_field_chain_string__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_this_field_chain_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Cellflow_this_field_chain_string__fn_apply {
  String v = "";
  Cellflow_this_field_chain_string__fn_apply put(String x) {
    p('fixture.dart:225:46 Cellflow_this_field_chain_string__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:232:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__fn_apply() async {
  p('fixture.dart:242:14 flow_this_field_chain_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Cellctrl_2__dynamic_call {
  String v = "";
  Cellctrl_2__dynamic_call put(String x) {
    p('fixture.dart:250:28 Cellctrl_2__dynamic_call.put');
    this.v = x;
    return this;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:258:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__dynamic_call();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Cellctrl_2__dynamic_fn {
  String v = "";
  Cellctrl_2__dynamic_fn put(String x) {
    p('fixture.dart:278:26 Cellctrl_2__dynamic_fn.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:285:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__dynamic_fn();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Cellctrl_2__fn_apply {
  String v = "";
  Cellctrl_2__fn_apply put(String x) {
    p('fixture.dart:304:24 Cellctrl_2__fn_apply.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:311:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__fn_apply();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__dynamic_call': flow_this_field_chain__dynamic_call, 'flow_this_field_chain__dynamic_fn': flow_this_field_chain__dynamic_fn, 'flow_this_field_chain__fn_apply': flow_this_field_chain__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_this_field_chain_string__dynamic_call': flow_this_field_chain_string__dynamic_call, 'flow_this_field_chain_string__dynamic_fn': flow_this_field_chain_string__dynamic_fn, 'flow_this_field_chain_string__fn_apply': flow_this_field_chain_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
