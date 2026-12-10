import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__await() async {
  p('fixture.dart:17:14 flow_declarator_initializer__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxThenE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__then() async {
  p('fixture.dart:29:14 flow_declarator_initializer__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxListenE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__listen() async {
  p('fixture.dart:42:14 flow_declarator_initializer__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:47:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxListenAE');
  var x = ctxSrc, y = 20;
  sink(x);
}

Future<void> flow_declarator_initializer__listen_async() async {
  p('fixture.dart:64:14 flow_declarator_initializer__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:69:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_declarator_initializer__awaitfor() async {
  p('fixture.dart:80:14 flow_declarator_initializer__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc, y = 20;
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxAwaitC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:96:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:102:14 ctxThenC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:108:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxListenC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:121:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:126:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxListenAC');
  var x = 10, y = ctxSrc;
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:143:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:148:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:159:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10, y = ctxSrc;
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:169:14 ctxAwaitSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__await() async {
  p('fixture.dart:175:14 flow_declarator_initializer_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:181:14 ctxThenSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__then() async {
  p('fixture.dart:187:14 flow_declarator_initializer_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:194:14 ctxListenSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__listen() async {
  p('fixture.dart:200:14 flow_declarator_initializer_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:205:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:216:14 ctxListenASE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

Future<void> flow_declarator_initializer_string__listen_async() async {
  p('fixture.dart:222:14 flow_declarator_initializer_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:227:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_declarator_initializer_string__awaitfor() async {
  p('fixture.dart:238:14 flow_declarator_initializer_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc, y = "c20";
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:248:14 ctxAwaitSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:254:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:260:14 ctxThenSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:266:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:273:14 ctxListenSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:279:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:284:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:295:14 ctxListenASC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:301:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:306:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:317:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10", y = ctxSrc;
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__await': flow_declarator_initializer__await, 'flow_declarator_initializer__then': flow_declarator_initializer__then, 'flow_declarator_initializer__listen': flow_declarator_initializer__listen, 'flow_declarator_initializer__listen_async': flow_declarator_initializer__listen_async, 'flow_declarator_initializer__awaitfor': flow_declarator_initializer__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_declarator_initializer_string__await': flow_declarator_initializer_string__await, 'flow_declarator_initializer_string__then': flow_declarator_initializer_string__then, 'flow_declarator_initializer_string__listen': flow_declarator_initializer_string__listen, 'flow_declarator_initializer_string__listen_async': flow_declarator_initializer_string__listen_async, 'flow_declarator_initializer_string__awaitfor': flow_declarator_initializer_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
