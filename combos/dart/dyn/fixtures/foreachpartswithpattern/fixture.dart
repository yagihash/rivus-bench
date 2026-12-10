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
    final l = [(10, ctxSrc)];
    final u = 30;
    for (var (a, b) in l) {
      sink(b);
    }
  }
}

Future<void> flow_foreachpat_second__dynamic_call() async {
  p('fixture.dart:22:14 flow_foreachpat_second__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxDynFnE');
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

Future<void> flow_foreachpat_second__dynamic_fn() async {
  p('fixture.dart:38:14 flow_foreachpat_second__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxApplyE');
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

Future<void> flow_foreachpat_second__fn_apply() async {
  p('fixture.dart:54:14 flow_foreachpat_second__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:61:16 CtxDynC.m');
    final l = [(10, 20)];
    final u = ctxSrc;
    for (var (a, b) in l) {
      sink(b);
    }
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:71:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:78:14 ctxDynFnC');
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sink(b);
  }
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:94:14 ctxApplyC');
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sink(b);
  }
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:103:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:110:16 CtxDynSE.m');
    final l = [("c10", ctxSrc)];
    final u = "c30";
    for (var (a, b) in l) {
      sinkString(b);
    }
  }
}

Future<void> flow_foreachpat_second_string__dynamic_call() async {
  p('fixture.dart:120:14 flow_foreachpat_second_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:127:14 ctxDynFnSE');
  final l = [("c10", ctxSrc)];
  final u = "c30";
  for (var (a, b) in l) {
    sinkString(b);
  }
}

Future<void> flow_foreachpat_second_string__dynamic_fn() async {
  p('fixture.dart:136:14 flow_foreachpat_second_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:143:14 ctxApplySE');
  final l = [("c10", ctxSrc)];
  final u = "c30";
  for (var (a, b) in l) {
    sinkString(b);
  }
}

Future<void> flow_foreachpat_second_string__fn_apply() async {
  p('fixture.dart:152:14 flow_foreachpat_second_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:159:16 CtxDynSC.m');
    final l = [("c10", "c20")];
    final u = ctxSrc;
    for (var (a, b) in l) {
      sinkString(b);
    }
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:169:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:176:14 ctxDynFnSC');
  final l = [("c10", "c20")];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sinkString(b);
  }
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:185:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:192:14 ctxApplySC');
  final l = [("c10", "c20")];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sinkString(b);
  }
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:201:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachpat_second__dynamic_call': flow_foreachpat_second__dynamic_call, 'flow_foreachpat_second__dynamic_fn': flow_foreachpat_second__dynamic_fn, 'flow_foreachpat_second__fn_apply': flow_foreachpat_second__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_foreachpat_second_string__dynamic_call': flow_foreachpat_second_string__dynamic_call, 'flow_foreachpat_second_string__dynamic_fn': flow_foreachpat_second_string__dynamic_fn, 'flow_foreachpat_second_string__fn_apply': flow_foreachpat_second_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
