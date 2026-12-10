import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> flow_not__await() async {
  p('fixture.dart:19:14 flow_not__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:26:13 ctxThenI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> flow_not__then() async {
  p('fixture.dart:34:14 flow_not__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:42:13 ctxListenI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> flow_not__listen() async {
  p('fixture.dart:50:14 flow_not__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:55:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:67:13 ctxListenAI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> flow_not__listen_async() async {
  p('fixture.dart:75:14 flow_not__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:80:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_not__awaitfor() async {
  p('fixture.dart:92:14 flow_not__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    ctxGot = (r ? 1 : 0) + (s ? 2 : 0);
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:106:13 ctxAwaitC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:114:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:121:13 ctxThenC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:129:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:137:13 ctxListenC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:145:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:150:68 func-lit');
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
  p('fixture.dart:162:13 ctxListenAC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:170:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:175:68 func-lit');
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
  p('fixture.dart:187:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final r = !(10 >= 0);
    final s = !20.isEven;
    ctxGot = (r ? 1 : 0) + (s ? 2 : 0);
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_not__await': flow_not__await, 'flow_not__then': flow_not__then, 'flow_not__listen': flow_not__listen, 'flow_not__listen_async': flow_not__listen_async, 'flow_not__awaitfor': flow_not__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
