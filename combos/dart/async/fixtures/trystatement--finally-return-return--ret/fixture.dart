import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__await(int a, int b, int e, int c) {
  p('fixture.dart:11:5 gflow_frr_try__await');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:26:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__await(a, b, e, c);
  return r;
}

Future<void> flow_frr_try__await() async {
  p('fixture.dart:37:14 flow_frr_try__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int gflow_frr_try__then(int a, int b, int e, int c) {
  p('fixture.dart:44:5 gflow_frr_try__then');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__then(a, b, e, c);
  return r;
}

Future<void> flow_frr_try__then() async {
  p('fixture.dart:70:14 flow_frr_try__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int gflow_frr_try__listen(int a, int b, int e, int c) {
  p('fixture.dart:78:5 gflow_frr_try__listen');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:93:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__listen(a, b, e, c);
  return r;
}

Future<void> flow_frr_try__listen() async {
  p('fixture.dart:104:14 flow_frr_try__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:109:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frr_try__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:121:5 gflow_frr_try__awaitfor');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> flow_frr_try__awaitfor() async {
  p('fixture.dart:136:14 flow_frr_try__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__awaitfor(a, b, e, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

int gflow_frr_cond__await(int a, int b, int e, int c) {
  p('fixture.dart:153:5 gflow_frr_cond__await');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:168:13 ctxAwaitI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__await(a, b, e, c);
  return r;
}

Future<void> flow_frr_cond__await() async {
  p('fixture.dart:179:14 flow_frr_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

int gflow_frr_cond__then(int a, int b, int e, int c) {
  p('fixture.dart:186:5 gflow_frr_cond__then');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:201:13 ctxThenI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__then(a, b, e, c);
  return r;
}

Future<void> flow_frr_cond__then() async {
  p('fixture.dart:212:14 flow_frr_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

int gflow_frr_cond__listen(int a, int b, int e, int c) {
  p('fixture.dart:220:5 gflow_frr_cond__listen');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:235:13 ctxListenI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__listen(a, b, e, c);
  return r;
}

Future<void> flow_frr_cond__listen() async {
  p('fixture.dart:246:14 flow_frr_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:251:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frr_cond__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:263:5 gflow_frr_cond__awaitfor');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> flow_frr_cond__awaitfor() async {
  p('fixture.dart:278:14 flow_frr_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__awaitfor(a, b, e, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

int gctrl_1__await(int a, int b, int e, int c) {
  p('fixture.dart:295:5 gctrl_1__await');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:310:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__await(a, b, e, c);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:321:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int gctrl_1__then(int a, int b, int e, int c) {
  p('fixture.dart:328:5 gctrl_1__then');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:343:13 ctxThenC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__then(a, b, e, c);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:354:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int gctrl_1__listen(int a, int b, int e, int c) {
  p('fixture.dart:362:5 gctrl_1__listen');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:377:13 ctxListenC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__listen(a, b, e, c);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:388:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:393:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gctrl_1__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:405:5 gctrl_1__awaitfor');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:420:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__awaitfor(a, b, e, c);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__await': flow_frr_try__await, 'flow_frr_try__then': flow_frr_try__then, 'flow_frr_try__listen': flow_frr_try__listen, 'flow_frr_try__awaitfor': flow_frr_try__awaitfor, 'flow_frr_cond__await': flow_frr_cond__await, 'flow_frr_cond__then': flow_frr_cond__then, 'flow_frr_cond__listen': flow_frr_cond__listen, 'flow_frr_cond__awaitfor': flow_frr_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
