import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown__await(int a, int b, int e, int c) {
  p('fixture.dart:11:5 gflow_frt_thrown__await');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__await(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__await() async {
  p('fixture.dart:43:14 flow_frt_thrown__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int gflow_frt_thrown__then(int a, int b, int e, int c) {
  p('fixture.dart:49:5 gflow_frt_thrown__then');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:64:14 ctxThenE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__then(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__then() async {
  p('fixture.dart:81:14 flow_frt_thrown__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int gflow_frt_thrown__listen(int a, int b, int e, int c) {
  p('fixture.dart:88:5 gflow_frt_thrown__listen');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:103:14 ctxListenE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__listen(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__listen() async {
  p('fixture.dart:120:14 flow_frt_thrown__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:125:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frt_thrown__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:136:5 gflow_frt_thrown__listen_async');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:151:14 ctxListenAE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__listen_async(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__listen_async() async {
  p('fixture.dart:168:14 flow_frt_thrown__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:173:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frt_thrown__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:184:5 gflow_frt_thrown__awaitfor');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> flow_frt_thrown__awaitfor() async {
  p('fixture.dart:199:14 flow_frt_thrown__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__awaitfor(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

int gflow_frt_cond__await(int a, int b, int e, int c) {
  p('fixture.dart:220:5 gflow_frt_cond__await');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:235:14 ctxAwaitI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__await(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__await() async {
  p('fixture.dart:252:14 flow_frt_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int gflow_frt_cond__then(int a, int b, int e, int c) {
  p('fixture.dart:258:5 gflow_frt_cond__then');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:273:14 ctxThenI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__then(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__then() async {
  p('fixture.dart:290:14 flow_frt_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int gflow_frt_cond__listen(int a, int b, int e, int c) {
  p('fixture.dart:297:5 gflow_frt_cond__listen');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:312:14 ctxListenI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__listen(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__listen() async {
  p('fixture.dart:329:14 flow_frt_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:334:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frt_cond__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:345:5 gflow_frt_cond__listen_async');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:360:14 ctxListenAI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__listen_async(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__listen_async() async {
  p('fixture.dart:377:14 flow_frt_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:382:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gflow_frt_cond__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:393:5 gflow_frt_cond__awaitfor');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> flow_frt_cond__awaitfor() async {
  p('fixture.dart:408:14 flow_frt_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__awaitfor(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

int gctrl_1__await(int a, int b, int e, int c) {
  p('fixture.dart:429:5 gctrl_1__await');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:444:14 ctxAwaitC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__await(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:461:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int gctrl_1__then(int a, int b, int e, int c) {
  p('fixture.dart:467:5 gctrl_1__then');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:482:14 ctxThenC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__then(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:499:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int gctrl_1__listen(int a, int b, int e, int c) {
  p('fixture.dart:506:5 gctrl_1__listen');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:521:14 ctxListenC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__listen(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:538:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:543:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gctrl_1__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:554:5 gctrl_1__listen_async');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:569:14 ctxListenAC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__listen_async(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:586:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:591:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int gctrl_1__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:602:5 gctrl_1__awaitfor');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:617:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__awaitfor(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

String gflow_frt_thrown_string__await(String a, String b, String e, int c) {
  p('fixture.dart:638:8 gflow_frt_thrown_string__await');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:653:14 ctxAwaitSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__await(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__await() async {
  p('fixture.dart:670:14 flow_frt_thrown_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String gflow_frt_thrown_string__then(String a, String b, String e, int c) {
  p('fixture.dart:676:8 gflow_frt_thrown_string__then');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:691:14 ctxThenSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__then(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__then() async {
  p('fixture.dart:708:14 flow_frt_thrown_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String gflow_frt_thrown_string__listen(String a, String b, String e, int c) {
  p('fixture.dart:715:8 gflow_frt_thrown_string__listen');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:730:14 ctxListenSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__listen(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__listen() async {
  p('fixture.dart:747:14 flow_frt_thrown_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:752:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gflow_frt_thrown_string__listen_async(String a, String b, String e, int c) {
  p('fixture.dart:763:8 gflow_frt_thrown_string__listen_async');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:778:14 ctxListenASE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__listen_async(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__listen_async() async {
  p('fixture.dart:795:14 flow_frt_thrown_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:800:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gflow_frt_thrown_string__awaitfor(String a, String b, String e, int c) {
  p('fixture.dart:811:8 gflow_frt_thrown_string__awaitfor');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> flow_frt_thrown_string__awaitfor() async {
  p('fixture.dart:826:14 flow_frt_thrown_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    try {
      final r = gflow_frt_thrown_string__awaitfor(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

String gctrl_2__await(String a, String b, String e, int c) {
  p('fixture.dart:847:8 gctrl_2__await');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:862:14 ctxAwaitSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__await(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:879:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String gctrl_2__then(String a, String b, String e, int c) {
  p('fixture.dart:885:8 gctrl_2__then');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:900:14 ctxThenSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__then(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:917:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String gctrl_2__listen(String a, String b, String e, int c) {
  p('fixture.dart:924:8 gctrl_2__listen');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:939:14 ctxListenSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__listen(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:956:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:961:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gctrl_2__listen_async(String a, String b, String e, int c) {
  p('fixture.dart:972:8 gctrl_2__listen_async');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:987:14 ctxListenASC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__listen_async(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:1004:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:1009:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String gctrl_2__awaitfor(String a, String b, String e, int c) {
  p('fixture.dart:1020:8 gctrl_2__awaitfor');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1035:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_2__awaitfor(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__await': flow_frt_thrown__await, 'flow_frt_thrown__then': flow_frt_thrown__then, 'flow_frt_thrown__listen': flow_frt_thrown__listen, 'flow_frt_thrown__listen_async': flow_frt_thrown__listen_async, 'flow_frt_thrown__awaitfor': flow_frt_thrown__awaitfor, 'flow_frt_cond__await': flow_frt_cond__await, 'flow_frt_cond__then': flow_frt_cond__then, 'flow_frt_cond__listen': flow_frt_cond__listen, 'flow_frt_cond__listen_async': flow_frt_cond__listen_async, 'flow_frt_cond__awaitfor': flow_frt_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_frt_thrown_string__await': flow_frt_thrown_string__await, 'flow_frt_thrown_string__then': flow_frt_thrown_string__then, 'flow_frt_thrown_string__listen': flow_frt_thrown_string__listen, 'flow_frt_thrown_string__listen_async': flow_frt_thrown_string__listen_async, 'flow_frt_thrown_string__awaitfor': flow_frt_thrown_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
