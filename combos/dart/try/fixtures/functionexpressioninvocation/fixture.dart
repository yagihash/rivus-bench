import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxTryETryRethrow(int ctxSrc) {
  p('fixture.dart:10:6 ctxTryETryRethrow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:16:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:20:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_invoke_arg__try_rethrow() {
  p('fixture.dart:33:6 flow_invoke_arg__try_rethrow');
  final ctxS = source();
  try {
    ctxTryETryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTryETrySwallow(int ctxSrc) {
  p('fixture.dart:41:5 ctxTryETrySwallow');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:47:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:51:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_invoke_arg__try_swallow() {
  p('fixture.dart:64:6 flow_invoke_arg__try_swallow');
  final ctxS = source();
  ctxTryETrySwallow(ctxS);
}

int ctxTryETryReturn(int ctxSrc) {
  p('fixture.dart:70:5 ctxTryETryReturn');
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:76:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:80:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_invoke_arg__try_return() {
  p('fixture.dart:93:6 flow_invoke_arg__try_return');
  final ctxS = source();
  final ctxV = ctxTryETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTryETryFinally(int ctxSrc) {
  p('fixture.dart:101:5 ctxTryETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:108:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:112:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_invoke_arg__try_finally() {
  p('fixture.dart:125:6 flow_invoke_arg__try_finally');
  final ctxS = source();
  final ctxV = ctxTryETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTryCTryRethrow(int ctxSrc) {
  p('fixture.dart:133:6 ctxTryCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:139:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:143:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_1__try_rethrow() {
  p('fixture.dart:156:6 ctrl_1__try_rethrow');
  final ctxS = source();
  try {
    ctxTryCTryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTryCTrySwallow(int ctxSrc) {
  p('fixture.dart:164:5 ctxTryCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:170:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:174:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_swallow() {
  p('fixture.dart:187:6 ctrl_1__try_swallow');
  final ctxS = source();
  ctxTryCTrySwallow(ctxS);
}

int ctxTryCTryReturn(int ctxSrc) {
  p('fixture.dart:193:5 ctxTryCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:199:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:203:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_1__try_return() {
  p('fixture.dart:216:6 ctrl_1__try_return');
  final ctxS = source();
  final ctxV = ctxTryCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTryCTryFinally(int ctxSrc) {
  p('fixture.dart:224:5 ctxTryCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:231:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:235:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_1__try_finally() {
  p('fixture.dart:248:6 ctrl_1__try_finally');
  final ctxS = source();
  final ctxV = ctxTryCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTrySETryRethrow(String ctxSrc) {
  p('fixture.dart:256:6 ctxTrySETryRethrow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:262:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:266:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void flow_invoke_arg_string__try_rethrow() {
  p('fixture.dart:279:6 flow_invoke_arg_string__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySETryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTrySETrySwallow(String ctxSrc) {
  p('fixture.dart:287:5 ctxTrySETrySwallow');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:293:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:297:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void flow_invoke_arg_string__try_swallow() {
  p('fixture.dart:310:6 flow_invoke_arg_string__try_swallow');
  final ctxS = sourceString();
  ctxTrySETrySwallow(ctxS);
}

int ctxTrySETryReturn(String ctxSrc) {
  p('fixture.dart:316:5 ctxTrySETryReturn');
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:322:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:326:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void flow_invoke_arg_string__try_return() {
  p('fixture.dart:339:6 flow_invoke_arg_string__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTrySETryFinally(String ctxSrc) {
  p('fixture.dart:347:5 ctxTrySETryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:354:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:358:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void flow_invoke_arg_string__try_finally() {
  p('fixture.dart:371:6 flow_invoke_arg_string__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySETryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

void ctxTrySCTryRethrow(String ctxSrc) {
  p('fixture.dart:379:6 ctxTrySCTryRethrow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:385:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:389:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    rethrow;
  }
}

void ctrl_2__try_rethrow() {
  p('fixture.dart:402:6 ctrl_2__try_rethrow');
  final ctxS = sourceString();
  try {
    ctxTrySCTryRethrow(ctxS);
  } catch (ctxE) {}
}

int ctxTrySCTrySwallow(String ctxSrc) {
  p('fixture.dart:410:5 ctxTrySCTrySwallow');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:416:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:420:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    throw StateError('ctx');
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_swallow() {
  p('fixture.dart:433:6 ctrl_2__try_swallow');
  final ctxS = sourceString();
  ctxTrySCTrySwallow(ctxS);
}

int ctxTrySCTryReturn(String ctxSrc) {
  p('fixture.dart:439:5 ctxTrySCTryReturn');
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:445:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:449:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
    return 1;
  } catch (ctxE) {
    return 0;
  }
}

void ctrl_2__try_return() {
  p('fixture.dart:462:6 ctrl_2__try_return');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryReturn(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

int ctxTrySCTryFinally(String ctxSrc) {
  p('fixture.dart:470:5 ctxTrySCTryFinally');
  var ctxR = 0;
  try {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:477:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:481:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  } finally {
    ctxR++;
  }
  return ctxR;
}

void ctrl_2__try_finally() {
  p('fixture.dart:494:6 ctrl_2__try_finally');
  final ctxS = sourceString();
  final ctxV = ctxTrySCTryFinally(ctxS);
  final ctxW = ctxV + 1;
  ctxW.isEven;
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__try_rethrow': flow_invoke_arg__try_rethrow, 'flow_invoke_arg__try_swallow': flow_invoke_arg__try_swallow, 'flow_invoke_arg__try_return': flow_invoke_arg__try_return, 'flow_invoke_arg__try_finally': flow_invoke_arg__try_finally, 'ctrl_1__try_rethrow': ctrl_1__try_rethrow, 'ctrl_1__try_swallow': ctrl_1__try_swallow, 'ctrl_1__try_return': ctrl_1__try_return, 'ctrl_1__try_finally': ctrl_1__try_finally, 'flow_invoke_arg_string__try_rethrow': flow_invoke_arg_string__try_rethrow, 'flow_invoke_arg_string__try_swallow': flow_invoke_arg_string__try_swallow, 'flow_invoke_arg_string__try_return': flow_invoke_arg_string__try_return, 'flow_invoke_arg_string__try_finally': flow_invoke_arg_string__try_finally, 'ctrl_2__try_rethrow': ctrl_2__try_rethrow, 'ctrl_2__try_swallow': ctrl_2__try_swallow, 'ctrl_2__try_return': ctrl_2__try_return, 'ctrl_2__try_finally': ctrl_2__try_finally};
