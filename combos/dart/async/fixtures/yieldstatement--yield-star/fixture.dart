import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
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
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__await() async {
  p('fixture.dart:30:14 flow_yield_star_value__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxThenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:38:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:42:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__then() async {
  p('fixture.dart:55:14 flow_yield_star_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:62:14 ctxListenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:64:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:68:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__listen() async {
  p('fixture.dart:81:14 flow_yield_star_value__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:86:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:97:14 ctxListenAE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:99:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:103:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__listen_async() async {
  p('fixture.dart:116:14 flow_yield_star_value__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:121:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_yield_star_value__awaitfor() async {
  p('fixture.dart:132:14 flow_yield_star_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:137:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:141:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxAwaitC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:157:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:161:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:180:14 ctxThenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:182:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:186:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:206:14 ctxListenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:208:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:212:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:241:14 ctxListenAC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:243:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:247:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:276:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:281:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:285:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxAwaitSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:301:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:305:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__await() async {
  p('fixture.dart:318:14 flow_yield_star_value_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:324:14 ctxThenSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:326:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:330:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__then() async {
  p('fixture.dart:343:14 flow_yield_star_value_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:350:14 ctxListenSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:352:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:356:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__listen() async {
  p('fixture.dart:369:14 flow_yield_star_value_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:374:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenASE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:387:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:391:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__listen_async() async {
  p('fixture.dart:404:14 flow_yield_star_value_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:409:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_yield_star_value_string__awaitfor() async {
  p('fixture.dart:420:14 flow_yield_star_value_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:425:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:429:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in outer(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:443:14 ctxAwaitSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:445:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:449:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:462:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:468:14 ctxThenSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:470:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:474:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:487:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:494:14 ctxListenSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:496:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:500:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:513:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:518:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:529:14 ctxListenASC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:531:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:535:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:548:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:553:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:564:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:569:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:573:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in outer(a)) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__await': flow_yield_star_value__await, 'flow_yield_star_value__then': flow_yield_star_value__then, 'flow_yield_star_value__listen': flow_yield_star_value__listen, 'flow_yield_star_value__listen_async': flow_yield_star_value__listen_async, 'flow_yield_star_value__awaitfor': flow_yield_star_value__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_yield_star_value_string__await': flow_yield_star_value_string__await, 'flow_yield_star_value_string__then': flow_yield_star_value_string__then, 'flow_yield_star_value_string__listen': flow_yield_star_value_string__listen, 'flow_yield_star_value_string__listen_async': flow_yield_star_value_string__listen_async, 'flow_yield_star_value_string__awaitfor': flow_yield_star_value_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
