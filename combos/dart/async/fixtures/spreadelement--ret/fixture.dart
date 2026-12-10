import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> flow_spread_all__await() async {
  p('fixture.dart:20:14 flow_spread_all__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxThenE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> flow_spread_all__then() async {
  p('fixture.dart:36:14 flow_spread_all__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxListenE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> flow_spread_all__listen() async {
  p('fixture.dart:53:14 flow_spread_all__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:58:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:70:13 ctxListenAE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> flow_spread_all__listen_async() async {
  p('fixture.dart:79:14 flow_spread_all__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:84:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_spread_all__awaitfor() async {
  p('fixture.dart:96:14 flow_spread_all__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    ctxGot = l[0] + l[1];
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:111:13 ctxAwaitC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:120:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:127:13 ctxThenC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:136:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:144:13 ctxListenC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:153:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:158:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:170:13 ctxListenAC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  return l[0] + l[1];
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:179:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:184:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:196:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    ctxGot = l[0] + l[1];
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all__await': flow_spread_all__await, 'flow_spread_all__then': flow_spread_all__then, 'flow_spread_all__listen': flow_spread_all__listen, 'flow_spread_all__listen_async': flow_spread_all__listen_async, 'flow_spread_all__awaitfor': flow_spread_all__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
