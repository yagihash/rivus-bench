import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

Future<void> flow_not__await() async {
  p('fixture.dart:19:14 flow_not__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:25:14 ctxThenI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

Future<void> flow_not__then() async {
  p('fixture.dart:33:14 flow_not__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:40:14 ctxListenI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

Future<void> flow_not__listen() async {
  p('fixture.dart:48:14 flow_not__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:53:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenAI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

Future<void> flow_not__listen_async() async {
  p('fixture.dart:72:14 flow_not__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_not__awaitfor() async {
  p('fixture.dart:88:14 flow_not__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final r = !(ctxSrc >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:108:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:114:14 ctxThenC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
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
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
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
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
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
    final r = !(10 >= 0);
    final s = !20.isEven;
    sink((r ? 1 : 0) + (s ? 2 : 0));
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_not__await': flow_not__await, 'flow_not__then': flow_not__then, 'flow_not__listen': flow_not__listen, 'flow_not__listen_async': flow_not__listen_async, 'flow_not__awaitfor': flow_not__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
