import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  var x = ctxSrc, y = 20;
  return x;
}

Future<void> flow_declarator_initializer__await() async {
  p('fixture.dart:17:14 flow_declarator_initializer__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:24:13 ctxThenE');
  var x = ctxSrc, y = 20;
  return x;
}

Future<void> flow_declarator_initializer__then() async {
  p('fixture.dart:30:14 flow_declarator_initializer__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxListenE');
  var x = ctxSrc, y = 20;
  return x;
}

Future<void> flow_declarator_initializer__listen() async {
  p('fixture.dart:44:14 flow_declarator_initializer__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:49:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_declarator_initializer__awaitfor() async {
  p('fixture.dart:61:14 flow_declarator_initializer__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc, y = 20;
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:73:13 ctxAwaitC');
  var x = 10, y = ctxSrc;
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:79:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:86:13 ctxThenC');
  var x = 10, y = ctxSrc;
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:92:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:100:13 ctxListenC');
  var x = 10, y = ctxSrc;
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:106:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:111:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:123:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 10, y = ctxSrc;
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__await': flow_declarator_initializer__await, 'flow_declarator_initializer__then': flow_declarator_initializer__then, 'flow_declarator_initializer__listen': flow_declarator_initializer__listen, 'flow_declarator_initializer__awaitfor': flow_declarator_initializer__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
