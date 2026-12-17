import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__try_rethrow(int a) {
  p('fixture.dart:10:5 idfnflow_fn_arg_result__try_rethrow');
  return a;
}

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:15:6 ctxTryETryRethrow');
  try {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__try_rethrow(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_fn_arg_result__try_rethrow() {
  p('fixture.dart:28:6 flow_fn_arg_result__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

int idfnflow_fn_arg_result__try_swallow(int a) {
  p('fixture.dart:36:5 idfnflow_fn_arg_result__try_swallow');
  return a;
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:41:5 ctxTryETrySwallow');
  try {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__try_swallow(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_fn_arg_result__try_swallow() {
  p('fixture.dart:54:6 flow_fn_arg_result__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

int idfnflow_fn_arg_result__try_return(int a) {
  p('fixture.dart:60:5 idfnflow_fn_arg_result__try_return');
  return a;
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:65:5 ctxTryETryReturn');
  try {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__try_return(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_fn_arg_result__try_return() {
  p('fixture.dart:78:6 flow_fn_arg_result__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int idfnflow_fn_arg_result__try_finally(int a) {
  p('fixture.dart:86:5 idfnflow_fn_arg_result__try_finally');
  return a;
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:91:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__try_finally(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_fn_arg_result__try_finally() {
  p('fixture.dart:105:6 flow_fn_arg_result__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int idfnctrl_1__try_rethrow(int a) {
  p('fixture.dart:113:5 idfnctrl_1__try_rethrow');
  return a;
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:118:6 ctxTryCTryRethrow');
  try {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__try_rethrow(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:131:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

int idfnctrl_1__try_swallow(int a) {
  p('fixture.dart:139:5 idfnctrl_1__try_swallow');
  return a;
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:144:5 ctxTryCTrySwallow');
  try {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__try_swallow(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:157:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

int idfnctrl_1__try_return(int a) {
  p('fixture.dart:163:5 idfnctrl_1__try_return');
  return a;
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:168:5 ctxTryCTryReturn');
  try {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__try_return(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:181:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int idfnctrl_1__try_finally(int a) {
  p('fixture.dart:189:5 idfnctrl_1__try_finally');
  return a;
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:194:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__try_finally(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:208:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

String idfnflow_fn_arg_result_string__try_rethrow(String a) {
  p('fixture.dart:216:8 idfnflow_fn_arg_result_string__try_rethrow');
  return a;
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:221:6 ctxTrySETryRethrow');
  try {
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__try_rethrow(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_fn_arg_result_string__try_rethrow() {
  p('fixture.dart:234:6 flow_fn_arg_result_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

String idfnflow_fn_arg_result_string__try_swallow(String a) {
  p('fixture.dart:242:8 idfnflow_fn_arg_result_string__try_swallow');
  return a;
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:247:5 ctxTrySETrySwallow');
  try {
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__try_swallow(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_fn_arg_result_string__try_swallow() {
  p('fixture.dart:260:6 flow_fn_arg_result_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

String idfnflow_fn_arg_result_string__try_return(String a) {
  p('fixture.dart:266:8 idfnflow_fn_arg_result_string__try_return');
  return a;
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:271:5 ctxTrySETryReturn');
  try {
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__try_return(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_fn_arg_result_string__try_return() {
  p('fixture.dart:284:6 flow_fn_arg_result_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

String idfnflow_fn_arg_result_string__try_finally(String a) {
  p('fixture.dart:292:8 idfnflow_fn_arg_result_string__try_finally');
  return a;
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:297:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__try_finally(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_fn_arg_result_string__try_finally() {
  p('fixture.dart:311:6 flow_fn_arg_result_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

String idfnctrl_2__try_rethrow(String a) {
  p('fixture.dart:319:8 idfnctrl_2__try_rethrow');
  return a;
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:324:6 ctxTrySCTryRethrow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__try_rethrow(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:337:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

String idfnctrl_2__try_swallow(String a) {
  p('fixture.dart:345:8 idfnctrl_2__try_swallow');
  return a;
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:350:5 ctxTrySCTrySwallow');
  try {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__try_swallow(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:363:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

String idfnctrl_2__try_return(String a) {
  p('fixture.dart:369:8 idfnctrl_2__try_return');
  return a;
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:374:5 ctxTrySCTryReturn');
  try {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__try_return(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:387:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

String idfnctrl_2__try_finally(String a) {
  p('fixture.dart:395:8 idfnctrl_2__try_finally');
  return a;
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:400:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__try_finally(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:414:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__try_rethrow': flow_fn_arg_result__try_rethrow, 'flow_fn_arg_result__try_swallow': flow_fn_arg_result__try_swallow, 'flow_fn_arg_result__try_return': flow_fn_arg_result__try_return, 'flow_fn_arg_result__try_finally': flow_fn_arg_result__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_fn_arg_result_string__try_rethrow': flow_fn_arg_result_string__try_rethrow, 'flow_fn_arg_result_string__try_swallow': flow_fn_arg_result_string__try_swallow, 'flow_fn_arg_result_string__try_return': flow_fn_arg_result_string__try_return, 'flow_fn_arg_result_string__try_finally': flow_fn_arg_result_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
