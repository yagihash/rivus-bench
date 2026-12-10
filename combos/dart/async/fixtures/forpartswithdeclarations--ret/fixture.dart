import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_first__await() async {
  p('fixture.dart:23:14 flow_forparts_first__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:13 ctxThenE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_first__then() async {
  p('fixture.dart:42:14 flow_forparts_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:13 ctxListenE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_first__listen() async {
  p('fixture.dart:62:14 flow_forparts_first__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:67:68 func-lit');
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
  p('fixture.dart:79:13 ctxListenAE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_first__listen_async() async {
  p('fixture.dart:91:14 flow_forparts_first__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:96:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_forparts_first__awaitfor() async {
  p('fixture.dart:108:14 flow_forparts_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:126:13 ctxAwaitI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_cond__await() async {
  p('fixture.dart:138:14 flow_forparts_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:145:13 ctxThenI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_cond__then() async {
  p('fixture.dart:157:14 flow_forparts_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:165:13 ctxListenI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_cond__listen() async {
  p('fixture.dart:177:14 flow_forparts_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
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
  p('fixture.dart:194:13 ctxListenAI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> flow_forparts_cond__listen_async() async {
  p('fixture.dart:206:14 flow_forparts_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_forparts_cond__awaitfor() async {
  p('fixture.dart:223:14 flow_forparts_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:241:13 ctxAwaitC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:253:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:260:13 ctxThenC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:272:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:280:13 ctxListenC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:292:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:297:68 func-lit');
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
  p('fixture.dart:309:13 ctxListenAC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:321:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:326:68 func-lit');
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
  p('fixture.dart:338:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first__await': flow_forparts_first__await, 'flow_forparts_first__then': flow_forparts_first__then, 'flow_forparts_first__listen': flow_forparts_first__listen, 'flow_forparts_first__listen_async': flow_forparts_first__listen_async, 'flow_forparts_first__awaitfor': flow_forparts_first__awaitfor, 'flow_forparts_cond__await': flow_forparts_cond__await, 'flow_forparts_cond__then': flow_forparts_cond__then, 'flow_forparts_cond__listen': flow_forparts_cond__listen, 'flow_forparts_cond__listen_async': flow_forparts_cond__listen_async, 'flow_forparts_cond__awaitfor': flow_forparts_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
