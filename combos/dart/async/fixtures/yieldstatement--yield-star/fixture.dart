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
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__await() async {
  p('fixture.dart:31:14 flow_yield_star_value__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:14 ctxThenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:39:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:43:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__then() async {
  p('fixture.dart:57:14 flow_yield_star_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:66:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:70:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__listen() async {
  p('fixture.dart:84:14 flow_yield_star_value__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:89:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_yield_star_value__awaitfor() async {
  p('fixture.dart:100:14 flow_yield_star_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:105:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:109:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxAwaitC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:126:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:130:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxThenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:152:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:156:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:14 ctxListenC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:179:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:183:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:197:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:213:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:218:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:222:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:237:14 ctxAwaitSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:239:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:243:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__await() async {
  p('fixture.dart:257:14 flow_yield_star_value_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:265:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:269:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__then() async {
  p('fixture.dart:283:14 flow_yield_star_value_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:290:14 ctxListenSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:292:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:296:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__listen() async {
  p('fixture.dart:310:14 flow_yield_star_value_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:315:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_yield_star_value_string__awaitfor() async {
  p('fixture.dart:326:14 flow_yield_star_value_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:331:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:335:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:350:14 ctxAwaitSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:352:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:356:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:370:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:376:14 ctxThenSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:378:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:382:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:396:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:403:14 ctxListenSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:405:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:409:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:423:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:428:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:439:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:444:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:448:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__await': flow_yield_star_value__await, 'flow_yield_star_value__then': flow_yield_star_value__then, 'flow_yield_star_value__listen': flow_yield_star_value__listen, 'flow_yield_star_value__awaitfor': flow_yield_star_value__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_yield_star_value_string__await': flow_yield_star_value_string__await, 'flow_yield_star_value_string__then': flow_yield_star_value_string__then, 'flow_yield_star_value_string__listen': flow_yield_star_value_string__listen, 'flow_yield_star_value_string__awaitfor': flow_yield_star_value_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
