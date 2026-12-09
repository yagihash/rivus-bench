import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:13:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_value__await() async {
  p('fixture.dart:27:14 flow_yield_value__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxThenE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:35:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_value__then() async {
  p('fixture.dart:49:14 flow_yield_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:56:14 ctxListenE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:58:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_value__listen() async {
  p('fixture.dart:72:14 flow_yield_value__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_yield_value__awaitfor() async {
  p('fixture.dart:83:14 flow_yield_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:88:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:103:14 ctxAwaitC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:105:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:119:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:125:14 ctxThenC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:127:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:141:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxListenC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:150:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:164:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:175:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:180:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:195:14 ctxAwaitSE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:197:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_value_string__await() async {
  p('fixture.dart:211:14 flow_yield_value_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:217:14 ctxThenSE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:219:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_value_string__then() async {
  p('fixture.dart:233:14 flow_yield_value_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:240:14 ctxListenSE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:242:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_value_string__listen() async {
  p('fixture.dart:256:14 flow_yield_value_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_yield_value_string__awaitfor() async {
  p('fixture.dart:267:14 flow_yield_value_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:272:22 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:287:14 ctxAwaitSC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:289:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:303:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxThenSC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:311:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:325:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:332:14 ctxListenSC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:334:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:348:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:359:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:364:22 gen');
      yield v;
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__await': flow_yield_value__await, 'flow_yield_value__then': flow_yield_value__then, 'flow_yield_value__listen': flow_yield_value__listen, 'flow_yield_value__awaitfor': flow_yield_value__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_yield_value_string__await': flow_yield_value_string__await, 'flow_yield_value_string__then': flow_yield_value_string__then, 'flow_yield_value_string__listen': flow_yield_value_string__listen, 'flow_yield_value_string__awaitfor': flow_yield_value_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
