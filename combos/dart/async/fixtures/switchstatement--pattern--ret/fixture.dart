import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__await() async {
  p('fixture.dart:28:14 flow_switch_a__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:13 ctxThenE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__then() async {
  p('fixture.dart:52:14 flow_switch_a__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxListenE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__listen() async {
  p('fixture.dart:77:14 flow_switch_a__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:82:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:94:13 ctxListenAE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_a__listen_async() async {
  p('fixture.dart:111:14 flow_switch_a__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:116:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_switch_a__awaitfor() async {
  p('fixture.dart:128:14 flow_switch_a__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = ctxSrc;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:151:13 ctxAwaitI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__await() async {
  p('fixture.dart:168:14 flow_switch_scrutinee__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:175:13 ctxThenI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__then() async {
  p('fixture.dart:192:14 flow_switch_scrutinee__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:200:13 ctxListenI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__listen() async {
  p('fixture.dart:217:14 flow_switch_scrutinee__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:234:13 ctxListenAI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_switch_scrutinee__listen_async() async {
  p('fixture.dart:251:14 flow_switch_scrutinee__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_switch_scrutinee__awaitfor() async {
  p('fixture.dart:268:14 flow_switch_scrutinee__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:291:13 ctxAwaitC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:308:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:315:13 ctxThenC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:332:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:340:13 ctxListenC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:357:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:362:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:374:13 ctxListenAC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:391:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:396:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:408:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    switch (s) {
      case < 0:
        x = 10;
      case >= 5:
        x = 20;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_switch_a__await': flow_switch_a__await, 'flow_switch_a__then': flow_switch_a__then, 'flow_switch_a__listen': flow_switch_a__listen, 'flow_switch_a__listen_async': flow_switch_a__listen_async, 'flow_switch_a__awaitfor': flow_switch_a__awaitfor, 'flow_switch_scrutinee__await': flow_switch_scrutinee__await, 'flow_switch_scrutinee__then': flow_switch_scrutinee__then, 'flow_switch_scrutinee__listen': flow_switch_scrutinee__listen, 'flow_switch_scrutinee__listen_async': flow_switch_scrutinee__listen_async, 'flow_switch_scrutinee__awaitfor': flow_switch_scrutinee__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
