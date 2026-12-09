import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first__await(int a, int b) {
  p('fixture.dart:11:5 sum2flow_first__await');
  return a + b;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__await(a, b);
  sink(r);
}

Future<void> flow_first__await() async {
  p('fixture.dart:25:14 flow_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int sum2flow_first__then(int a, int b) {
  p('fixture.dart:31:5 sum2flow_first__then');
  return a + b;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__then(a, b);
  sink(r);
}

Future<void> flow_first__then() async {
  p('fixture.dart:45:14 flow_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int sum2flow_first__listen(int a, int b) {
  p('fixture.dart:52:5 sum2flow_first__listen');
  return a + b;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__listen(a, b);
  sink(r);
}

Future<void> flow_first__listen() async {
  p('fixture.dart:66:14 flow_first__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int sum2flow_first__awaitfor(int a, int b) {
  p('fixture.dart:77:5 sum2flow_first__awaitfor');
  return a + b;
}

Future<void> flow_first__awaitfor() async {
  p('fixture.dart:82:14 flow_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__awaitfor(a, b);
    sink(r);
  }
}

int sum2ctrl_1__await(int a, int b) {
  p('fixture.dart:95:5 sum2ctrl_1__await');
  return a + b;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__await(a, b);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int sum2ctrl_1__then(int a, int b) {
  p('fixture.dart:115:5 sum2ctrl_1__then');
  return a + b;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__then(a, b);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:129:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int sum2ctrl_1__listen(int a, int b) {
  p('fixture.dart:136:5 sum2ctrl_1__listen');
  return a + b;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:141:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__listen(a, b);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:150:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int sum2ctrl_1__awaitfor(int a, int b) {
  p('fixture.dart:161:5 sum2ctrl_1__awaitfor');
  return a + b;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:166:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__awaitfor(a, b);
    sink(r);
  }
}

String sum2flow_first_string__await(String a, String b) {
  p('fixture.dart:179:8 sum2flow_first_string__await');
  return a + b;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:184:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__await(a, b);
  sinkString(r);
}

Future<void> flow_first_string__await() async {
  p('fixture.dart:193:14 flow_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String sum2flow_first_string__then(String a, String b) {
  p('fixture.dart:199:8 sum2flow_first_string__then');
  return a + b;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:204:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__then(a, b);
  sinkString(r);
}

Future<void> flow_first_string__then() async {
  p('fixture.dart:213:14 flow_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String sum2flow_first_string__listen(String a, String b) {
  p('fixture.dart:220:8 sum2flow_first_string__listen');
  return a + b;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__listen(a, b);
  sinkString(r);
}

Future<void> flow_first_string__listen() async {
  p('fixture.dart:234:14 flow_first_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String sum2flow_first_string__awaitfor(String a, String b) {
  p('fixture.dart:245:8 sum2flow_first_string__awaitfor');
  return a + b;
}

Future<void> flow_first_string__awaitfor() async {
  p('fixture.dart:250:14 flow_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = sum2flow_first_string__awaitfor(a, b);
    sinkString(r);
  }
}

String sum2ctrl_2__await(String a, String b) {
  p('fixture.dart:263:8 sum2ctrl_2__await');
  return a + b;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:268:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__await(a, b);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:277:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String sum2ctrl_2__then(String a, String b) {
  p('fixture.dart:283:8 sum2ctrl_2__then');
  return a + b;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:288:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__then(a, b);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:297:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String sum2ctrl_2__listen(String a, String b) {
  p('fixture.dart:304:8 sum2ctrl_2__listen');
  return a + b;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__listen(a, b);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:318:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String sum2ctrl_2__awaitfor(String a, String b) {
  p('fixture.dart:329:8 sum2ctrl_2__awaitfor');
  return a + b;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:334:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = sum2ctrl_2__awaitfor(a, b);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__await': flow_first__await, 'flow_first__then': flow_first__then, 'flow_first__listen': flow_first__listen, 'flow_first__awaitfor': flow_first__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_first_string__await': flow_first_string__await, 'flow_first_string__then': flow_first_string__then, 'flow_first_string__listen': flow_first_string__listen, 'flow_first_string__awaitfor': flow_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
