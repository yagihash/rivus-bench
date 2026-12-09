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
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

Future<void> flow_left__await() async {
  p('fixture.dart:18:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:24:14 ctxThenI');
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

Future<void> flow_left__then() async {
  p('fixture.dart:31:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:38:14 ctxListenI');
  final u = 30;
  final r = ctxSrc >= 20;
  sink(r ? 1 : 0);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:45:14 flow_left__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:56:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final r = ctxSrc >= 20;
    sink(r ? 1 : 0);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:67:14 ctxAwaitC');
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:74:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:80:14 ctxThenC');
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:87:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:94:14 ctxListenC');
  final u = ctxSrc;
  final r = 10 >= 20;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:101:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:112:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final r = 10 >= 20;
    sink(r ? 1 : 0);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
