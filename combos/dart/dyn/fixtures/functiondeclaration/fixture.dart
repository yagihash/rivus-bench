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
    int pass(int v) {
      p('fixture.dart:14:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    sink(r);
  }
}

Future<void> flow_fn_arg_return__dynamic_call() async {
  p('fixture.dart:25:14 flow_fn_arg_return__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxDynFnE');
  int pass(int v) {
    p('fixture.dart:34:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

Future<void> flow_fn_arg_return__dynamic_fn() async {
  p('fixture.dart:44:14 flow_fn_arg_return__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxApplyE');
  int pass(int v) {
    p('fixture.dart:53:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

Future<void> flow_fn_arg_return__fn_apply() async {
  p('fixture.dart:63:14 flow_fn_arg_return__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:70:16 CtxDynC.m');
    int pass(int v) {
      p('fixture.dart:72:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:83:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxDynFnC');
  int pass(int v) {
    p('fixture.dart:92:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:109:14 ctxApplyC');
  int pass(int v) {
    p('fixture.dart:111:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:121:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:128:16 CtxDynSE.m');
    String pass(String v) {
      p('fixture.dart:130:12 pass');
      return v;
    }
    final a = ctxSrc;
    final u = "c20";
    final r = pass(a);
    sinkString(r);
  }
}

Future<void> flow_fn_arg_return_string__dynamic_call() async {
  p('fixture.dart:141:14 flow_fn_arg_return_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnSE');
  String pass(String v) {
    p('fixture.dart:150:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

Future<void> flow_fn_arg_return_string__dynamic_fn() async {
  p('fixture.dart:160:14 flow_fn_arg_return_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxApplySE');
  String pass(String v) {
    p('fixture.dart:169:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

Future<void> flow_fn_arg_return_string__fn_apply() async {
  p('fixture.dart:179:14 flow_fn_arg_return_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:186:16 CtxDynSC.m');
    String pass(String v) {
      p('fixture.dart:188:12 pass');
      return v;
    }
    final a = "c10";
    final u = ctxSrc;
    final r = pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:199:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:206:14 ctxDynFnSC');
  String pass(String v) {
    p('fixture.dart:208:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:218:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySC');
  String pass(String v) {
    p('fixture.dart:227:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:237:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__dynamic_call': flow_fn_arg_return__dynamic_call, 'flow_fn_arg_return__dynamic_fn': flow_fn_arg_return__dynamic_fn, 'flow_fn_arg_return__fn_apply': flow_fn_arg_return__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_fn_arg_return_string__dynamic_call': flow_fn_arg_return_string__dynamic_call, 'flow_fn_arg_return_string__dynamic_fn': flow_fn_arg_return_string__dynamic_fn, 'flow_fn_arg_return_string__fn_apply': flow_fn_arg_return_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
