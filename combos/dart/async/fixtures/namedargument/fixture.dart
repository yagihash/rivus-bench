import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h__await({int w = 0, int h = 0}) {
  p('fixture.dart:11:5 area2flow_named_h__await');
  return h + w;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__await(h: a, w: b);
  sink(r);
}

Future<void> flow_named_h__await() async {
  p('fixture.dart:25:14 flow_named_h__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int area2flow_named_h__then({int w = 0, int h = 0}) {
  p('fixture.dart:31:5 area2flow_named_h__then');
  return h + w;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__then(h: a, w: b);
  sink(r);
}

Future<void> flow_named_h__then() async {
  p('fixture.dart:45:14 flow_named_h__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int area2flow_named_h__listen({int w = 0, int h = 0}) {
  p('fixture.dart:52:5 area2flow_named_h__listen');
  return h + w;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__listen(h: a, w: b);
  sink(r);
}

Future<void> flow_named_h__listen() async {
  p('fixture.dart:66:14 flow_named_h__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:71:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int area2flow_named_h__awaitfor({int w = 0, int h = 0}) {
  p('fixture.dart:82:5 area2flow_named_h__awaitfor');
  return h + w;
}

Future<void> flow_named_h__awaitfor() async {
  p('fixture.dart:87:14 flow_named_h__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__awaitfor(h: a, w: b);
    sink(r);
  }
}

int area2ctrl_1__await({int w = 0, int h = 0}) {
  p('fixture.dart:100:5 area2ctrl_1__await');
  return h + w;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:105:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__await(h: a, w: b);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:114:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int area2ctrl_1__then({int w = 0, int h = 0}) {
  p('fixture.dart:120:5 area2ctrl_1__then');
  return h + w;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:125:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__then(h: a, w: b);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:134:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int area2ctrl_1__listen({int w = 0, int h = 0}) {
  p('fixture.dart:141:5 area2ctrl_1__listen');
  return h + w;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:146:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__listen(h: a, w: b);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:155:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:160:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int area2ctrl_1__awaitfor({int w = 0, int h = 0}) {
  p('fixture.dart:171:5 area2ctrl_1__awaitfor');
  return h + w;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:176:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__awaitfor(h: a, w: b);
    sink(r);
  }
}

String area2flow_named_h_string__await({String w = "", String h = ""}) {
  p('fixture.dart:189:8 area2flow_named_h_string__await');
  return h + w;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:194:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__await(h: a, w: b);
  sinkString(r);
}

Future<void> flow_named_h_string__await() async {
  p('fixture.dart:203:14 flow_named_h_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String area2flow_named_h_string__then({String w = "", String h = ""}) {
  p('fixture.dart:209:8 area2flow_named_h_string__then');
  return h + w;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:214:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__then(h: a, w: b);
  sinkString(r);
}

Future<void> flow_named_h_string__then() async {
  p('fixture.dart:223:14 flow_named_h_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String area2flow_named_h_string__listen({String w = "", String h = ""}) {
  p('fixture.dart:230:8 area2flow_named_h_string__listen');
  return h + w;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:235:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__listen(h: a, w: b);
  sinkString(r);
}

Future<void> flow_named_h_string__listen() async {
  p('fixture.dart:244:14 flow_named_h_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:249:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String area2flow_named_h_string__awaitfor({String w = "", String h = ""}) {
  p('fixture.dart:260:8 area2flow_named_h_string__awaitfor');
  return h + w;
}

Future<void> flow_named_h_string__awaitfor() async {
  p('fixture.dart:265:14 flow_named_h_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = area2flow_named_h_string__awaitfor(h: a, w: b);
    sinkString(r);
  }
}

String area2ctrl_2__await({String w = "", String h = ""}) {
  p('fixture.dart:278:8 area2ctrl_2__await');
  return h + w;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:283:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__await(h: a, w: b);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:292:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String area2ctrl_2__then({String w = "", String h = ""}) {
  p('fixture.dart:298:8 area2ctrl_2__then');
  return h + w;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:303:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__then(h: a, w: b);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:312:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String area2ctrl_2__listen({String w = "", String h = ""}) {
  p('fixture.dart:319:8 area2ctrl_2__listen');
  return h + w;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:324:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__listen(h: a, w: b);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:333:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:338:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String area2ctrl_2__awaitfor({String w = "", String h = ""}) {
  p('fixture.dart:349:8 area2ctrl_2__awaitfor');
  return h + w;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:354:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = area2ctrl_2__awaitfor(h: a, w: b);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__await': flow_named_h__await, 'flow_named_h__then': flow_named_h__then, 'flow_named_h__listen': flow_named_h__listen, 'flow_named_h__awaitfor': flow_named_h__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_named_h_string__await': flow_named_h_string__await, 'flow_named_h_string__then': flow_named_h_string__then, 'flow_named_h_string__listen': flow_named_h_string__listen, 'flow_named_h_string__awaitfor': flow_named_h_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
