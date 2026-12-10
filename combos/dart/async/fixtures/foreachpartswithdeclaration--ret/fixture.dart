import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_await_for_elem__await(int v) async* {
  p('fixture.dart:11:13 genflow_await_for_elem__await');
  yield v;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__await(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_await_for_elem__await() async {
  p('fixture.dart:27:14 flow_await_for_elem__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Stream<int> genflow_await_for_elem__then(int v) async* {
  p('fixture.dart:34:13 genflow_await_for_elem__then');
  yield v;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__then(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_await_for_elem__then() async {
  p('fixture.dart:50:14 flow_await_for_elem__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Stream<int> genflow_await_for_elem__listen(int v) async* {
  p('fixture.dart:58:13 genflow_await_for_elem__listen');
  yield v;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__listen(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_await_for_elem__listen() async {
  p('fixture.dart:74:14 flow_await_for_elem__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:79:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_await_for_elem__listen_async(int v) async* {
  p('fixture.dart:91:13 genflow_await_for_elem__listen_async');
  yield v;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:96:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__listen_async(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_await_for_elem__listen_async() async {
  p('fixture.dart:107:14 flow_await_for_elem__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:112:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_await_for_elem__awaitfor(int v) async* {
  p('fixture.dart:124:13 genflow_await_for_elem__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem__awaitfor() async {
  p('fixture.dart:129:14 flow_await_for_elem__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in genflow_await_for_elem__awaitfor(a)) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

Stream<int> genctrl_1__await(int v) async* {
  p('fixture.dart:146:13 genctrl_1__await');
  yield v;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__await(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__then(int v) async* {
  p('fixture.dart:169:13 genctrl_1__then');
  yield v;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:174:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__then(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Stream<int> genctrl_1__listen(int v) async* {
  p('fixture.dart:193:13 genctrl_1__listen');
  yield v;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:198:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__listen(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genctrl_1__listen_async(int v) async* {
  p('fixture.dart:226:13 genctrl_1__listen_async');
  yield v;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:231:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__listen_async(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genctrl_1__awaitfor(int v) async* {
  p('fixture.dart:259:13 genctrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:264:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in genctrl_1__awaitfor(a)) {
      r = x;
    }
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__await': flow_await_for_elem__await, 'flow_await_for_elem__then': flow_await_for_elem__then, 'flow_await_for_elem__listen': flow_await_for_elem__listen, 'flow_await_for_elem__listen_async': flow_await_for_elem__listen_async, 'flow_await_for_elem__awaitfor': flow_await_for_elem__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
