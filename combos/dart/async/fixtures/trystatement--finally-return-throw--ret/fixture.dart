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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:26:13 ctxAwaitE');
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
  return x;
}

Future<void> flow_frt_thrown__await() async {
  p('fixture.dart:43:14 flow_frt_thrown__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__then(int a, int b, int e, int c) {
  p('fixture.dart:50:5 gflow_frt_thrown__then');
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

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxThenE');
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
  return x;
}

Future<void> flow_frt_thrown__then() async {
  p('fixture.dart:82:14 flow_frt_thrown__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int gflow_frt_thrown__listen(int a, int b, int e, int c) {
  p('fixture.dart:90:5 gflow_frt_thrown__listen');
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

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:105:13 ctxListenE');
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
  return x;
}

Future<void> flow_frt_thrown__listen() async {
  p('fixture.dart:122:14 flow_frt_thrown__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:127:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frt_thrown__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:139:5 gflow_frt_thrown__listen_async');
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

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:154:13 ctxListenAE');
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
  return x;
}

Future<void> flow_frt_thrown__listen_async() async {
  p('fixture.dart:171:14 flow_frt_thrown__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:176:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frt_thrown__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:188:5 gflow_frt_thrown__awaitfor');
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
  p('fixture.dart:203:14 flow_frt_thrown__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

int gflow_frt_cond__await(int a, int b, int e, int c) {
  p('fixture.dart:226:5 gflow_frt_cond__await');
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

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:241:13 ctxAwaitI');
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
  return x;
}

Future<void> flow_frt_cond__await() async {
  p('fixture.dart:258:14 flow_frt_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__then(int a, int b, int e, int c) {
  p('fixture.dart:265:5 gflow_frt_cond__then');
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

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:280:13 ctxThenI');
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
  return x;
}

Future<void> flow_frt_cond__then() async {
  p('fixture.dart:297:14 flow_frt_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

int gflow_frt_cond__listen(int a, int b, int e, int c) {
  p('fixture.dart:305:5 gflow_frt_cond__listen');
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

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:320:13 ctxListenI');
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
  return x;
}

Future<void> flow_frt_cond__listen() async {
  p('fixture.dart:337:14 flow_frt_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:342:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frt_cond__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:354:5 gflow_frt_cond__listen_async');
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

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:369:13 ctxListenAI');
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
  return x;
}

Future<void> flow_frt_cond__listen_async() async {
  p('fixture.dart:386:14 flow_frt_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:391:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gflow_frt_cond__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:403:5 gflow_frt_cond__awaitfor');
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
  p('fixture.dart:418:14 flow_frt_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

int gctrl_1__await(int a, int b, int e, int c) {
  p('fixture.dart:441:5 gctrl_1__await');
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

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:456:13 ctxAwaitC');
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
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:473:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int gctrl_1__then(int a, int b, int e, int c) {
  p('fixture.dart:480:5 gctrl_1__then');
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

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:495:13 ctxThenC');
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
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:512:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int gctrl_1__listen(int a, int b, int e, int c) {
  p('fixture.dart:520:5 gctrl_1__listen');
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

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:535:13 ctxListenC');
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
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:552:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:557:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gctrl_1__listen_async(int a, int b, int e, int c) {
  p('fixture.dart:569:5 gctrl_1__listen_async');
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

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:584:13 ctxListenAC');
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
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:601:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:606:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int gctrl_1__awaitfor(int a, int b, int e, int c) {
  p('fixture.dart:618:5 gctrl_1__awaitfor');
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
  p('fixture.dart:633:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__await': flow_frt_thrown__await, 'flow_frt_thrown__then': flow_frt_thrown__then, 'flow_frt_thrown__listen': flow_frt_thrown__listen, 'flow_frt_thrown__listen_async': flow_frt_thrown__listen_async, 'flow_frt_thrown__awaitfor': flow_frt_thrown__awaitfor, 'flow_frt_cond__await': flow_frt_cond__await, 'flow_frt_cond__then': flow_frt_cond__then, 'flow_frt_cond__listen': flow_frt_cond__listen, 'flow_frt_cond__listen_async': flow_frt_cond__listen_async, 'flow_frt_cond__awaitfor': flow_frt_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
