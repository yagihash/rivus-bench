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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__await(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__await() async {
  p('fixture.dart:24:14 flow_await_for_elem__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__then(int v) async* {
  p('fixture.dart:31:13 genvflow_await_for_elem__then');
  yield v;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__then(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__then() async {
  p('fixture.dart:44:14 flow_await_for_elem__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__listen(int v) async* {
  p('fixture.dart:52:13 genvflow_await_for_elem__listen');
  yield v;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__listen(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__listen() async {
  p('fixture.dart:65:14 flow_await_for_elem__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:70:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genvflow_await_for_elem__listen_async(int v) async* {
  p('fixture.dart:82:13 genvflow_await_for_elem__listen_async');
  yield v;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:87:13 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__listen_async(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__listen_async() async {
  p('fixture.dart:95:14 flow_await_for_elem__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genvflow_await_for_elem__awaitfor(int v) async* {
  p('fixture.dart:112:13 genvflow_await_for_elem__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem__awaitfor() async {
  p('fixture.dart:117:14 flow_await_for_elem__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__awaitfor(a)) x];
    ctxGot = l[0];
  }
  sink(ctxGot);
}

Stream<int> genvctrl_1__await(int v) async* {
  p('fixture.dart:131:13 genvctrl_1__await');
  yield v;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__await(a)) x];
  return l[0];
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__then(int v) async* {
  p('fixture.dart:151:13 genvctrl_1__then');
  yield v;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__then(a)) x];
  return l[0];
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Stream<int> genvctrl_1__listen(int v) async* {
  p('fixture.dart:172:13 genvctrl_1__listen');
  yield v;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__listen(a)) x];
  return l[0];
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:190:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genvctrl_1__listen_async(int v) async* {
  p('fixture.dart:202:13 genvctrl_1__listen_async');
  yield v;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__listen_async(a)) x];
  return l[0];
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:215:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genvctrl_1__awaitfor(int v) async* {
  p('fixture.dart:232:13 genvctrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:237:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__awaitfor(a)) x];
    ctxGot = l[0];
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__await': flow_await_for_elem__await, 'flow_await_for_elem__then': flow_await_for_elem__then, 'flow_await_for_elem__listen': flow_await_for_elem__listen, 'flow_await_for_elem__listen_async': flow_await_for_elem__listen_async, 'flow_await_for_elem__awaitfor': flow_await_for_elem__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
