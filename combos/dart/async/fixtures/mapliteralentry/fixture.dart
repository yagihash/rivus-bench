import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_value__await() async {
  p('fixture.dart:20:14 flow_entry_value__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_value__then() async {
  p('fixture.dart:35:14 flow_entry_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_value__listen() async {
  p('fixture.dart:51:14 flow_entry_value__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:56:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_value__listen_async() async {
  p('fixture.dart:76:14 flow_entry_value__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:81:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_entry_value__awaitfor() async {
  p('fixture.dart:92:14 flow_entry_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:105:14 ctxAwaitI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_lookup__await() async {
  p('fixture.dart:114:14 flow_entry_lookup__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_lookup__then() async {
  p('fixture.dart:129:14 flow_entry_lookup__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:136:14 ctxListenI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_lookup__listen() async {
  p('fixture.dart:145:14 flow_entry_lookup__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:150:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:161:14 ctxListenAI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> flow_entry_lookup__listen_async() async {
  p('fixture.dart:170:14 flow_entry_lookup__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:175:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_entry_lookup__awaitfor() async {
  p('fixture.dart:186:14 flow_entry_lookup__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:199:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:208:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:214:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:223:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:239:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:244:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:255:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:264:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:269:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:280:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:293:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> flow_entry_value_string__await() async {
  p('fixture.dart:302:14 flow_entry_value_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:308:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> flow_entry_value_string__then() async {
  p('fixture.dart:317:14 flow_entry_value_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:324:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> flow_entry_value_string__listen() async {
  p('fixture.dart:333:14 flow_entry_value_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:338:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:349:14 ctxListenASE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> flow_entry_value_string__listen_async() async {
  p('fixture.dart:358:14 flow_entry_value_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:363:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_entry_value_string__awaitfor() async {
  p('fixture.dart:374:14 flow_entry_value_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: ""};
    sinkString(m[k & 1] ?? "mark");
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:387:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:396:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:402:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:411:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:418:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:427:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:432:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:443:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:452:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:457:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:468:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final k = 20;
    final m = {0: a, 1: ""};
    sinkString(m[k & 1] ?? "mark");
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_entry_value__await': flow_entry_value__await, 'flow_entry_value__then': flow_entry_value__then, 'flow_entry_value__listen': flow_entry_value__listen, 'flow_entry_value__listen_async': flow_entry_value__listen_async, 'flow_entry_value__awaitfor': flow_entry_value__awaitfor, 'flow_entry_lookup__await': flow_entry_lookup__await, 'flow_entry_lookup__then': flow_entry_lookup__then, 'flow_entry_lookup__listen': flow_entry_lookup__listen, 'flow_entry_lookup__listen_async': flow_entry_lookup__listen_async, 'flow_entry_lookup__awaitfor': flow_entry_lookup__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_entry_value_string__await': flow_entry_value_string__await, 'flow_entry_value_string__then': flow_entry_value_string__then, 'flow_entry_value_string__listen': flow_entry_value_string__listen, 'flow_entry_value_string__listen_async': flow_entry_value_string__listen_async, 'flow_entry_value_string__awaitfor': flow_entry_value_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
