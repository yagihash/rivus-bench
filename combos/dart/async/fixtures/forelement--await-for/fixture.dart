import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem__await(int v) async* {
  p('fixture.dart:11:13 genvflow_await_for_elem__await');
  yield v;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__await(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__await() async {
  p('fixture.dart:24:14 flow_await_for_elem__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Stream<int> genvflow_await_for_elem__then(int v) async* {
  p('fixture.dart:30:13 genvflow_await_for_elem__then');
  yield v;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__then(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__then() async {
  p('fixture.dart:43:14 flow_await_for_elem__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Stream<int> genvflow_await_for_elem__listen(int v) async* {
  p('fixture.dart:50:13 genvflow_await_for_elem__listen');
  yield v;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__listen(a)) x];
  sink(l[0]);
}

Future<void> flow_await_for_elem__listen() async {
  p('fixture.dart:63:14 flow_await_for_elem__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> genvflow_await_for_elem__awaitfor(int v) async* {
  p('fixture.dart:79:13 genvflow_await_for_elem__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem__awaitfor() async {
  p('fixture.dart:84:14 flow_await_for_elem__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__awaitfor(a)) x];
    sink(l[0]);
  }
}

Stream<int> genvctrl_1__await(int v) async* {
  p('fixture.dart:96:13 genvctrl_1__await');
  yield v;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__await(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Stream<int> genvctrl_1__then(int v) async* {
  p('fixture.dart:115:13 genvctrl_1__then');
  yield v;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__then(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:128:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Stream<int> genvctrl_1__listen(int v) async* {
  p('fixture.dart:135:13 genvctrl_1__listen');
  yield v;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:140:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__listen(a)) x];
  sink(l[0]);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:148:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:153:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> genvctrl_1__awaitfor(int v) async* {
  p('fixture.dart:164:13 genvctrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:169:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__awaitfor(a)) x];
    sink(l[0]);
  }
}

Stream<String> genvflow_await_for_elem_string__await(String v) async* {
  p('fixture.dart:181:16 genvflow_await_for_elem_string__await');
  yield v;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:186:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__await(a)) x];
  sinkString(l[0]);
}

Future<void> flow_await_for_elem_string__await() async {
  p('fixture.dart:194:14 flow_await_for_elem_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Stream<String> genvflow_await_for_elem_string__then(String v) async* {
  p('fixture.dart:200:16 genvflow_await_for_elem_string__then');
  yield v;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__then(a)) x];
  sinkString(l[0]);
}

Future<void> flow_await_for_elem_string__then() async {
  p('fixture.dart:213:14 flow_await_for_elem_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Stream<String> genvflow_await_for_elem_string__listen(String v) async* {
  p('fixture.dart:220:16 genvflow_await_for_elem_string__listen');
  yield v;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__listen(a)) x];
  sinkString(l[0]);
}

Future<void> flow_await_for_elem_string__listen() async {
  p('fixture.dart:233:14 flow_await_for_elem_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:238:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> genvflow_await_for_elem_string__awaitfor(String v) async* {
  p('fixture.dart:249:16 genvflow_await_for_elem_string__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem_string__awaitfor() async {
  p('fixture.dart:254:14 flow_await_for_elem_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem_string__awaitfor(a)) x];
    sinkString(l[0]);
  }
}

Stream<String> genvctrl_2__await(String v) async* {
  p('fixture.dart:266:16 genvctrl_2__await');
  yield v;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:271:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__await(a)) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:279:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Stream<String> genvctrl_2__then(String v) async* {
  p('fixture.dart:285:16 genvctrl_2__then');
  yield v;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__then(a)) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:298:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Stream<String> genvctrl_2__listen(String v) async* {
  p('fixture.dart:305:16 genvctrl_2__listen');
  yield v;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__listen(a)) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:318:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:323:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> genvctrl_2__awaitfor(String v) async* {
  p('fixture.dart:334:16 genvctrl_2__awaitfor');
  yield v;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:339:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final l = [await for (final x in genvctrl_2__awaitfor(a)) x];
    sinkString(l[0]);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__await': flow_await_for_elem__await, 'flow_await_for_elem__then': flow_await_for_elem__then, 'flow_await_for_elem__listen': flow_await_for_elem__listen, 'flow_await_for_elem__awaitfor': flow_await_for_elem__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_await_for_elem_string__await': flow_await_for_elem_string__await, 'flow_await_for_elem_string__then': flow_await_for_elem_string__then, 'flow_await_for_elem_string__listen': flow_await_for_elem_string__listen, 'flow_await_for_elem_string__awaitfor': flow_await_for_elem_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
