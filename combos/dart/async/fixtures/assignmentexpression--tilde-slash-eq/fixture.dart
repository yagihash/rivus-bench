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
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__await() async {
  p('fixture.dart:20:14 flow_old_left__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__then() async {
  p('fixture.dart:35:14 flow_old_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> flow_old_left__listen() async {
  p('fixture.dart:51:14 flow_old_left__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_old_left__awaitfor() async {
  p('fixture.dart:62:14 flow_old_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    num x = ctxSrc;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:75:14 ctxAwaitC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:84:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxThenC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:99:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:106:14 ctxListenC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:115:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:126:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    num x = 10;
    x ~/= 20;
    final y = x.toInt();
    sink(y);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_left__await': flow_old_left__await, 'flow_old_left__then': flow_old_left__then, 'flow_old_left__listen': flow_old_left__listen, 'flow_old_left__awaitfor': flow_old_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
