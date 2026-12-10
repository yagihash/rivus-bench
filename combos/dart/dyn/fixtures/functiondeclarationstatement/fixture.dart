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
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:17:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

Future<void> flow_localfn_capture__dynamic_call() async {
  p('fixture.dart:26:14 flow_localfn_capture__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:38:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> flow_localfn_capture__dynamic_fn() async {
  p('fixture.dart:46:14 flow_localfn_capture__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:53:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:58:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> flow_localfn_capture__fn_apply() async {
  p('fixture.dart:66:14 flow_localfn_capture__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:73:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:78:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:94:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:99:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:119:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:127:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:134:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    String pick(String v) {
      p('fixture.dart:139:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

Future<void> flow_localfn_capture_string__dynamic_call() async {
  p('fixture.dart:148:14 flow_localfn_capture_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:155:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:160:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> flow_localfn_capture_string__dynamic_fn() async {
  p('fixture.dart:168:14 flow_localfn_capture_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:175:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:180:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> flow_localfn_capture_string__fn_apply() async {
  p('fixture.dart:188:14 flow_localfn_capture_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:195:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    String pick(String v) {
      p('fixture.dart:200:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:209:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:216:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:221:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:236:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:241:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:249:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__dynamic_call': flow_localfn_capture__dynamic_call, 'flow_localfn_capture__dynamic_fn': flow_localfn_capture__dynamic_fn, 'flow_localfn_capture__fn_apply': flow_localfn_capture__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_localfn_capture_string__dynamic_call': flow_localfn_capture_string__dynamic_call, 'flow_localfn_capture_string__dynamic_fn': flow_localfn_capture_string__dynamic_fn, 'flow_localfn_capture_string__fn_apply': flow_localfn_capture_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
