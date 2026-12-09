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
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_left__await() async {
  p('fixture.dart:19:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxThenE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_left__then() async {
  p('fixture.dart:33:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxListenE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:48:14 flow_left__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:59:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final x = ctxSrc ~/ 20;
    final y = x.toInt();
    sink(y);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:71:14 ctxAwaitC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:79:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:85:14 ctxThenC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:93:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxListenC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:108:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:119:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final x = 10 ~/ 20;
    final y = x.toInt();
    sink(y);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
