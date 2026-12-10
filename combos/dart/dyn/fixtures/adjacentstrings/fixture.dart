import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynI.m');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

Future<void> flow_joined__dynamic_call() async {
  p('fixture.dart:23:14 flow_joined__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:30:14 ctxDynFnI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> flow_joined__dynamic_fn() async {
  p('fixture.dart:40:14 flow_joined__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:47:14 ctxApplyI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> flow_joined__fn_apply() async {
  p('fixture.dart:57:14 flow_joined__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:64:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:75:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:82:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:92:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:109:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSI {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:116:16 CtxDynSI.m');
    final a = ctxSrc;
    final u = "c20";
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

Future<void> flow_joined_string__dynamic_call() async {
  p('fixture.dart:127:14 flow_joined_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSI(String ctxSrc) async {
  p('fixture.dart:134:14 ctxDynFnSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> flow_joined_string__dynamic_fn() async {
  p('fixture.dart:144:14 flow_joined_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSI;
  await ctxF(ctxS);
}

Future<void> ctxApplySI(String ctxSrc) async {
  p('fixture.dart:151:14 ctxApplySI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> flow_joined_string__fn_apply() async {
  p('fixture.dart:161:14 flow_joined_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySI, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:168:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:179:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:186:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:196:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:203:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:213:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__dynamic_call': flow_joined__dynamic_call, 'flow_joined__dynamic_fn': flow_joined__dynamic_fn, 'flow_joined__fn_apply': flow_joined__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_joined_string__dynamic_call': flow_joined_string__dynamic_call, 'flow_joined_string__dynamic_fn': flow_joined_string__dynamic_fn, 'flow_joined_string__fn_apply': flow_joined_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
