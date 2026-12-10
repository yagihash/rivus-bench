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
    final u = 30;
    var x = 20;
    try {
      try {
        throw ctxSrc;
      } catch (e) {
        rethrow;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> flow_rethrown_param__dynamic_call() async {
  p('fixture.dart:29:14 flow_rethrown_param__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxDynFnE');
  final u = 30;
  var x = 20;
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_rethrown_param__dynamic_fn() async {
  p('fixture.dart:52:14 flow_rethrown_param__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:59:14 ctxApplyE');
  final u = 30;
  var x = 20;
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_rethrown_param__fn_apply() async {
  p('fixture.dart:75:14 flow_rethrown_param__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:82:16 CtxDynC.m');
    final u = 30;
    var x = ctxSrc;
    try {
      try {
        throw 10;
      } catch (e) {
        rethrow;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:106:14 ctxDynFnC');
  final u = 30;
  var x = ctxSrc;
  try {
    try {
      throw 10;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxApplyC');
  final u = 30;
  var x = ctxSrc;
  try {
    try {
      throw 10;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:152:16 CtxDynSE.m');
    final u = "c30";
    var x = "c20";
    try {
      try {
        throw ctxSrc;
      } catch (e) {
        rethrow;
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> flow_rethrown_param_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_rethrown_param_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:176:14 ctxDynFnSE');
  final u = "c30";
  var x = "c20";
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_rethrown_param_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_rethrown_param_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:199:14 ctxApplySE');
  final u = "c30";
  var x = "c20";
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_rethrown_param_string__fn_apply() async {
  p('fixture.dart:215:14 flow_rethrown_param_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:222:16 CtxDynSC.m');
    final u = "c30";
    var x = ctxSrc;
    try {
      try {
        throw "c10";
      } catch (e) {
        rethrow;
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:246:14 ctxDynFnSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    try {
      throw "c10";
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:269:14 ctxApplySC');
  final u = "c30";
  var x = ctxSrc;
  try {
    try {
      throw "c10";
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_rethrown_param__dynamic_call': flow_rethrown_param__dynamic_call, 'flow_rethrown_param__dynamic_fn': flow_rethrown_param__dynamic_fn, 'flow_rethrown_param__fn_apply': flow_rethrown_param__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_rethrown_param_string__dynamic_call': flow_rethrown_param_string__dynamic_call, 'flow_rethrown_param_string__dynamic_fn': flow_rethrown_param_string__dynamic_fn, 'flow_rethrown_param_string__fn_apply': flow_rethrown_param_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
