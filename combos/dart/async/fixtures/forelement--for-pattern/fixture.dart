import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__await() async {
  p('fixture.dart:19:14 flow_for_pattern_bind__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__then() async {
  p('fixture.dart:33:14 flow_for_pattern_bind__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__listen() async {
  p('fixture.dart:48:14 flow_for_pattern_bind__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:53:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__listen_async() async {
  p('fixture.dart:72:14 flow_for_pattern_bind__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for_pattern_bind__awaitfor() async {
  p('fixture.dart:88:14 flow_for_pattern_bind__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:108:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:122:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:137:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:142:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:161:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:177:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:189:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__await() async {
  p('fixture.dart:197:14 flow_for_pattern_bind_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:203:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__then() async {
  p('fixture.dart:211:14 flow_for_pattern_bind_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:218:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__listen() async {
  p('fixture.dart:226:14 flow_for_pattern_bind_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:231:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:242:14 ctxListenASE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__listen_async() async {
  p('fixture.dart:250:14 flow_for_pattern_bind_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:255:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for_pattern_bind_string__awaitfor() async {
  p('fixture.dart:266:14 flow_for_pattern_bind_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sinkString(l[0]);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:278:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:286:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:292:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:300:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:307:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:315:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:320:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:331:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:339:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:344:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:355:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sinkString(l[0]);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_pattern_bind__await': flow_for_pattern_bind__await, 'flow_for_pattern_bind__then': flow_for_pattern_bind__then, 'flow_for_pattern_bind__listen': flow_for_pattern_bind__listen, 'flow_for_pattern_bind__listen_async': flow_for_pattern_bind__listen_async, 'flow_for_pattern_bind__awaitfor': flow_for_pattern_bind__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_for_pattern_bind_string__await': flow_for_pattern_bind_string__await, 'flow_for_pattern_bind_string__then': flow_for_pattern_bind_string__then, 'flow_for_pattern_bind_string__listen': flow_for_pattern_bind_string__listen, 'flow_for_pattern_bind_string__listen_async': flow_for_pattern_bind_string__listen_async, 'flow_for_pattern_bind_string__awaitfor': flow_for_pattern_bind_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
