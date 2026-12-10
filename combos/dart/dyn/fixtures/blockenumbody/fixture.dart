import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg__dynamic_call {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__dynamic_call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:19:7 Lvflow_enum_method_arg__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:26:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__dynamic_call.low;
    final r = l.bump(a);
    sink(r);
  }
}

Future<void> flow_enum_method_arg__dynamic_call() async {
  p('fixture.dart:36:14 flow_enum_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

enum Lvflow_enum_method_arg__dynamic_fn {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__dynamic_fn(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:51:7 Lvflow_enum_method_arg__dynamic_fn.bump');
    return rank + by;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__dynamic_fn.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__dynamic_fn() async {
  p('fixture.dart:66:14 flow_enum_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

enum Lvflow_enum_method_arg__fn_apply {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__fn_apply(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:81:7 Lvflow_enum_method_arg__fn_apply.bump');
    return rank + by;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:87:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__fn_apply.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__fn_apply() async {
  p('fixture.dart:96:14 flow_enum_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

enum Lvctrl_1__dynamic_call {
  low(0),
  high(-5);

  const Lvctrl_1__dynamic_call(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:110:7 Lvctrl_1__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:117:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__dynamic_call.low;
    final r = l.bump(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

enum Lvctrl_1__dynamic_fn {
  low(0),
  high(-5);

  const Lvctrl_1__dynamic_fn(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:142:7 Lvctrl_1__dynamic_fn.bump');
    return rank + by;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__dynamic_fn.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:157:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

enum Lvctrl_1__fn_apply {
  low(0),
  high(-5);

  const Lvctrl_1__fn_apply(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:172:7 Lvctrl_1__fn_apply.bump');
    return rank + by;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:178:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__fn_apply.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:187:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

enum Lvflow_enum_method_arg_string__dynamic_call {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__dynamic_call(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:201:10 Lvflow_enum_method_arg_string__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:208:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final l = Lvflow_enum_method_arg_string__dynamic_call.low;
    final r = l.bump(a);
    sinkString(r);
  }
}

Future<void> flow_enum_method_arg_string__dynamic_call() async {
  p('fixture.dart:218:14 flow_enum_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

enum Lvflow_enum_method_arg_string__dynamic_fn {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__dynamic_fn(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:233:10 Lvflow_enum_method_arg_string__dynamic_fn.bump');
    return rank + by;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:239:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__dynamic_fn.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__dynamic_fn() async {
  p('fixture.dart:248:14 flow_enum_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

enum Lvflow_enum_method_arg_string__fn_apply {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__fn_apply(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:263:10 Lvflow_enum_method_arg_string__fn_apply.bump');
    return rank + by;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__fn_apply.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__fn_apply() async {
  p('fixture.dart:278:14 flow_enum_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

enum Lvctrl_2__dynamic_call {
  low(""),
  high("mark");

  const Lvctrl_2__dynamic_call(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:292:10 Lvctrl_2__dynamic_call.bump');
    return rank + by;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:299:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final l = Lvctrl_2__dynamic_call.low;
    final r = l.bump(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:309:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

enum Lvctrl_2__dynamic_fn {
  low(""),
  high("mark");

  const Lvctrl_2__dynamic_fn(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:324:10 Lvctrl_2__dynamic_fn.bump');
    return rank + by;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:330:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__dynamic_fn.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:339:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

enum Lvctrl_2__fn_apply {
  low(""),
  high("mark");

  const Lvctrl_2__fn_apply(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:354:10 Lvctrl_2__fn_apply.bump');
    return rank + by;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:360:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__fn_apply.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:369:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__dynamic_call': flow_enum_method_arg__dynamic_call, 'flow_enum_method_arg__dynamic_fn': flow_enum_method_arg__dynamic_fn, 'flow_enum_method_arg__fn_apply': flow_enum_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_enum_method_arg_string__dynamic_call': flow_enum_method_arg_string__dynamic_call, 'flow_enum_method_arg_string__dynamic_fn': flow_enum_method_arg_string__dynamic_fn, 'flow_enum_method_arg_string__fn_apply': flow_enum_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
