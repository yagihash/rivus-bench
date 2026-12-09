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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__await(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_try__await() async {
  p('fixture.dart:37:14 flow_frr_try__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int gflow_frr_try__then(int a, int b, int e, int c) {
  p('fixture.dart:43:5 gflow_frr_try__then');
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

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__then(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_try__then() async {
  p('fixture.dart:69:14 flow_frr_try__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int gflow_frr_try__listen(int a, int b, int e, int c) {
  p('fixture.dart:76:5 gflow_frr_try__listen');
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

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:91:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__listen(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_try__listen() async {
  p('fixture.dart:102:14 flow_frr_try__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:107:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frr_try__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:118:5 gflow_frr_try__awaitfor');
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
  p('fixture.dart:133:14 flow_frr_try__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__awaitfor(a, b, e, c);
    sink(r);
  }
}

int gflow_frr_cond__await(int a, int b, int e, int c) {
  p('fixture.dart:148:5 gflow_frr_cond__await');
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

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__await(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_cond__await() async {
  p('fixture.dart:174:14 flow_frr_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int gflow_frr_cond__then(int a, int b, int e, int c) {
  p('fixture.dart:180:5 gflow_frr_cond__then');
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

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:195:14 ctxThenI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__then(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_cond__then() async {
  p('fixture.dart:206:14 flow_frr_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int gflow_frr_cond__listen(int a, int b, int e, int c) {
  p('fixture.dart:213:5 gflow_frr_cond__listen');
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

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:228:14 ctxListenI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__listen(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_cond__listen() async {
  p('fixture.dart:239:14 flow_frr_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:244:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frr_cond__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:255:5 gflow_frr_cond__awaitfor');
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
  p('fixture.dart:270:14 flow_frr_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__awaitfor(a, b, e, c);
    sink(r);
  }
}

int gctrl_1__await(int a, int b, int e, int c) {
  p('fixture.dart:285:5 gctrl_1__await');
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

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:300:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__await(a, b, e, c);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:311:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int gctrl_1__then(int a, int b, int e, int c) {
  p('fixture.dart:317:5 gctrl_1__then');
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

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:332:14 ctxThenC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__then(a, b, e, c);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:343:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int gctrl_1__listen(int a, int b, int e, int c) {
  p('fixture.dart:350:5 gctrl_1__listen');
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

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:365:14 ctxListenC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__listen(a, b, e, c);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:376:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:381:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gctrl_1__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:392:5 gctrl_1__awaitfor');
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
  p('fixture.dart:407:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__awaitfor(a, b, e, c);
    sink(r);
  }
}

String gflow_frr_try_string__await(String a, String b, String e, int c) {
  p('fixture.dart:422:8 gflow_frr_try_string__await');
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

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:437:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__await(a, b, e, c);
  sinkString(r);
}

Future<void> flow_frr_try_string__await() async {
  p('fixture.dart:448:14 flow_frr_try_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String gflow_frr_try_string__then(String a, String b, String e, int c) {
  p('fixture.dart:454:8 gflow_frr_try_string__then');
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

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:469:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__then(a, b, e, c);
  sinkString(r);
}

Future<void> flow_frr_try_string__then() async {
  p('fixture.dart:480:14 flow_frr_try_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String gflow_frr_try_string__listen(String a, String b, String e, int c) {
  p('fixture.dart:487:8 gflow_frr_try_string__listen');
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

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:502:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__listen(a, b, e, c);
  sinkString(r);
}

Future<void> flow_frr_try_string__listen() async {
  p('fixture.dart:513:14 flow_frr_try_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:518:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gflow_frr_try_string__awaitfor(String a, String b, String e, int c) {
  p('fixture.dart:529:8 gflow_frr_try_string__awaitfor');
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

Future<void> flow_frr_try_string__awaitfor() async {
  p('fixture.dart:544:14 flow_frr_try_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    final r = gflow_frr_try_string__awaitfor(a, b, e, c);
    sinkString(r);
  }
}

String gctrl_2__await(String a, String b, String e, int c) {
  p('fixture.dart:559:8 gctrl_2__await');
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

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:574:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__await(a, b, e, c);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:585:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String gctrl_2__then(String a, String b, String e, int c) {
  p('fixture.dart:591:8 gctrl_2__then');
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

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:606:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__then(a, b, e, c);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:617:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String gctrl_2__listen(String a, String b, String e, int c) {
  p('fixture.dart:624:8 gctrl_2__listen');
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

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:639:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__listen(a, b, e, c);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:650:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:655:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gctrl_2__awaitfor(String a, String b, String e, int c) {
  p('fixture.dart:666:8 gctrl_2__awaitfor');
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

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:681:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_2__awaitfor(a, b, e, c);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__await': flow_frr_try__await, 'flow_frr_try__then': flow_frr_try__then, 'flow_frr_try__listen': flow_frr_try__listen, 'flow_frr_try__awaitfor': flow_frr_try__awaitfor, 'flow_frr_cond__await': flow_frr_cond__await, 'flow_frr_cond__then': flow_frr_cond__then, 'flow_frr_cond__listen': flow_frr_cond__listen, 'flow_frr_cond__awaitfor': flow_frr_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_frr_try_string__await': flow_frr_try_string__await, 'flow_frr_try_string__then': flow_frr_try_string__then, 'flow_frr_try_string__listen': flow_frr_try_string__listen, 'flow_frr_try_string__awaitfor': flow_frr_try_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
