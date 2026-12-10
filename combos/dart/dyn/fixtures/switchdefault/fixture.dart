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
    var x = 0;
    final u = 30;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

Future<void> flow_default_case__dynamic_call() async {
  p('fixture.dart:28:14 flow_default_case__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxDynFnE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__dynamic_fn() async {
  p('fixture.dart:50:14 flow_default_case__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxApplyE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__fn_apply() async {
  p('fixture.dart:72:14 flow_default_case__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:79:16 CtxDynC.m');
    var x = 0;
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = 10;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:95:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:102:14 ctxDynFnC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:117:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:139:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:146:16 CtxDynSE.m');
    var x = "";
    final u = "c30";
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = "c20";
    }
    sinkString(x);
  }
}

Future<void> flow_default_case_string__dynamic_call() async {
  p('fixture.dart:162:14 flow_default_case_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:169:14 ctxDynFnSE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__dynamic_fn() async {
  p('fixture.dart:184:14 flow_default_case_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:191:14 ctxApplySE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__fn_apply() async {
  p('fixture.dart:206:14 flow_default_case_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:213:16 CtxDynSC.m');
    var x = "";
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = "c10";
        break;
      default:
        x = "c20";
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:236:14 ctxDynFnSC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:251:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:258:14 ctxApplySC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:273:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case__dynamic_call': flow_default_case__dynamic_call, 'flow_default_case__dynamic_fn': flow_default_case__dynamic_fn, 'flow_default_case__fn_apply': flow_default_case__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_default_case_string__dynamic_call': flow_default_case_string__dynamic_call, 'flow_default_case_string__dynamic_fn': flow_default_case_string__dynamic_fn, 'flow_default_case_string__fn_apply': flow_default_case_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
