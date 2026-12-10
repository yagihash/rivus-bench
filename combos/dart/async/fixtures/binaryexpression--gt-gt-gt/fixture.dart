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
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

Future<void> flow_left__await() async {
  p('fixture.dart:18:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxThenE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

Future<void> flow_left__then() async {
  p('fixture.dart:31:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxListenE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:45:14 flow_left__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:50:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxListenAE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

Future<void> flow_left__listen_async() async {
  p('fixture.dart:68:14 flow_left__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:84:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:95:14 ctxAwaitC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:102:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxThenC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:115:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:122:14 ctxListenC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:129:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:134:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:145:14 ctxListenAC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:152:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:157:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:168:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    sink(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__listen_async': flow_left__listen_async, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
