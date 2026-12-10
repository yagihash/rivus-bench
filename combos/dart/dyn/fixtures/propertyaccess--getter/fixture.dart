import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__dynamic_call {
  final int _v;
  Gxflow_getter_field__dynamic_call(this._v);
  int get v {
    p('fixture.dart:14:11 Gxflow_getter_field__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:18:11 Gxflow_getter_field__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:25:16 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__dynamic_call(a).v;
    final y = Gxflow_getter_field__dynamic_call(b).w;
    sink(x + y);
  }
}

Future<void> flow_getter_field__dynamic_call() async {
  p('fixture.dart:36:14 flow_getter_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Gxflow_getter_field__dynamic_fn {
  final int _v;
  Gxflow_getter_field__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:46:11 Gxflow_getter_field__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:50:11 Gxflow_getter_field__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:56:14 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__dynamic_fn(a).v;
  final y = Gxflow_getter_field__dynamic_fn(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__dynamic_fn() async {
  p('fixture.dart:66:14 flow_getter_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Gxflow_getter_field__fn_apply {
  final int _v;
  Gxflow_getter_field__fn_apply(this._v);
  int get v {
    p('fixture.dart:76:11 Gxflow_getter_field__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:80:11 Gxflow_getter_field__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:86:14 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__fn_apply(a).v;
  final y = Gxflow_getter_field__fn_apply(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__fn_apply() async {
  p('fixture.dart:96:14 flow_getter_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Gxctrl_1__dynamic_call {
  final int _v;
  Gxctrl_1__dynamic_call(this._v);
  int get v {
    p('fixture.dart:105:11 Gxctrl_1__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:109:11 Gxctrl_1__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:116:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__dynamic_call(a).v;
    final y = Gxctrl_1__dynamic_call(b).w;
    sink(x + y);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Gxctrl_1__dynamic_fn {
  final int _v;
  Gxctrl_1__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:137:11 Gxctrl_1__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:141:11 Gxctrl_1__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:147:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__dynamic_fn(a).v;
  final y = Gxctrl_1__dynamic_fn(b).w;
  sink(x + y);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:157:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Gxctrl_1__fn_apply {
  final int _v;
  Gxctrl_1__fn_apply(this._v);
  int get v {
    p('fixture.dart:167:11 Gxctrl_1__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:171:11 Gxctrl_1__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:177:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__fn_apply(a).v;
  final y = Gxctrl_1__fn_apply(b).w;
  sink(x + y);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:187:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Gxflow_getter_field_string__dynamic_call {
  final String _v;
  Gxflow_getter_field_string__dynamic_call(this._v);
  String get v {
    p('fixture.dart:196:14 Gxflow_getter_field_string__dynamic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:200:14 Gxflow_getter_field_string__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:207:16 CtxDynSE.m');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__dynamic_call(a).v;
    final y = Gxflow_getter_field_string__dynamic_call(b).w;
    sinkString(x + y);
  }
}

Future<void> flow_getter_field_string__dynamic_call() async {
  p('fixture.dart:218:14 flow_getter_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Gxflow_getter_field_string__dynamic_fn {
  final String _v;
  Gxflow_getter_field_string__dynamic_fn(this._v);
  String get v {
    p('fixture.dart:228:14 Gxflow_getter_field_string__dynamic_fn.v');
    return _v;
  }
  String get w {
    p('fixture.dart:232:14 Gxflow_getter_field_string__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:238:14 ctxDynFnSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__dynamic_fn(a).v;
  final y = Gxflow_getter_field_string__dynamic_fn(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__dynamic_fn() async {
  p('fixture.dart:248:14 flow_getter_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Gxflow_getter_field_string__fn_apply {
  final String _v;
  Gxflow_getter_field_string__fn_apply(this._v);
  String get v {
    p('fixture.dart:258:14 Gxflow_getter_field_string__fn_apply.v');
    return _v;
  }
  String get w {
    p('fixture.dart:262:14 Gxflow_getter_field_string__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:268:14 ctxApplySE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__fn_apply(a).v;
  final y = Gxflow_getter_field_string__fn_apply(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__fn_apply() async {
  p('fixture.dart:278:14 flow_getter_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Gxctrl_2__dynamic_call {
  final String _v;
  Gxctrl_2__dynamic_call(this._v);
  String get v {
    p('fixture.dart:287:14 Gxctrl_2__dynamic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:291:14 Gxctrl_2__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:298:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__dynamic_call(a).v;
    final y = Gxctrl_2__dynamic_call(b).w;
    sinkString(x + y);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:309:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Gxctrl_2__dynamic_fn {
  final String _v;
  Gxctrl_2__dynamic_fn(this._v);
  String get v {
    p('fixture.dart:319:14 Gxctrl_2__dynamic_fn.v');
    return _v;
  }
  String get w {
    p('fixture.dart:323:14 Gxctrl_2__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:329:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__dynamic_fn(a).v;
  final y = Gxctrl_2__dynamic_fn(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:339:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Gxctrl_2__fn_apply {
  final String _v;
  Gxctrl_2__fn_apply(this._v);
  String get v {
    p('fixture.dart:349:14 Gxctrl_2__fn_apply.v');
    return _v;
  }
  String get w {
    p('fixture.dart:353:14 Gxctrl_2__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:359:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__fn_apply(a).v;
  final y = Gxctrl_2__fn_apply(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:369:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__dynamic_call': flow_getter_field__dynamic_call, 'flow_getter_field__dynamic_fn': flow_getter_field__dynamic_fn, 'flow_getter_field__fn_apply': flow_getter_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_getter_field_string__dynamic_call': flow_getter_field_string__dynamic_call, 'flow_getter_field_string__dynamic_fn': flow_getter_field_string__dynamic_fn, 'flow_getter_field_string__fn_apply': flow_getter_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
