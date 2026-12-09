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
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> flow_for_3_body__await() async {
  p('fixture.dart:20:14 flow_for_3_body__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> flow_for_3_body__then() async {
  p('fixture.dart:35:14 flow_for_3_body__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> flow_for_3_body__listen() async {
  p('fixture.dart:51:14 flow_for_3_body__listen');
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

Future<void> flow_for_3_body__awaitfor() async {
  p('fixture.dart:67:14 flow_for_3_body__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:80:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:89:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:104:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:111:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:120:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:125:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:136:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:149:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> flow_for_3_body_string__await() async {
  p('fixture.dart:158:14 flow_for_3_body_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:164:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> flow_for_3_body_string__then() async {
  p('fixture.dart:173:14 flow_for_3_body_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:180:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> flow_for_3_body_string__listen() async {
  p('fixture.dart:189:14 flow_for_3_body_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:194:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_for_3_body_string__awaitfor() async {
  p('fixture.dart:205:14 flow_for_3_body_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:218:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:227:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:233:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:242:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:249:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:258:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:263:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:274:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_3_body__await': flow_for_3_body__await, 'flow_for_3_body__then': flow_for_3_body__then, 'flow_for_3_body__listen': flow_for_3_body__listen, 'flow_for_3_body__awaitfor': flow_for_3_body__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_for_3_body_string__await': flow_for_3_body_string__await, 'flow_for_3_body_string__then': flow_for_3_body_string__then, 'flow_for_3_body_string__listen': flow_for_3_body_string__listen, 'flow_for_3_body_string__awaitfor': flow_for_3_body_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
