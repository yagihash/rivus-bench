import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:13:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:17:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_star_value__await() async {
  p('fixture.dart:31:14 flow_yield_star_value__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxThenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:40:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:44:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_star_value__then() async {
  p('fixture.dart:58:14 flow_yield_star_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:68:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:72:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_star_value__listen() async {
  p('fixture.dart:86:14 flow_yield_star_value__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:91:68 func-lit');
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
  p('fixture.dart:103:13 ctxListenAE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:105:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:109:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_star_value__listen_async() async {
  p('fixture.dart:123:14 flow_yield_star_value__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:128:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_yield_star_value__awaitfor() async {
  p('fixture.dart:140:14 flow_yield_star_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:146:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:150:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:166:13 ctxAwaitC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:168:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:172:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:193:13 ctxThenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:195:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:199:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:221:13 ctxListenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:223:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:227:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:241:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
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
  p('fixture.dart:258:13 ctxListenAC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:260:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:264:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:278:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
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
  p('fixture.dart:295:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:301:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:305:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__await': flow_yield_star_value__await, 'flow_yield_star_value__then': flow_yield_star_value__then, 'flow_yield_star_value__listen': flow_yield_star_value__listen, 'flow_yield_star_value__listen_async': flow_yield_star_value__listen_async, 'flow_yield_star_value__awaitfor': flow_yield_star_value__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
