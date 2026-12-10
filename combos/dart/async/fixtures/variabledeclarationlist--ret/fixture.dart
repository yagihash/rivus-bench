import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

Future<void> flow_list_earlier_declarator__await() async {
  p('fixture.dart:18:14 flow_list_earlier_declarator__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:25:13 ctxThenE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

Future<void> flow_list_earlier_declarator__then() async {
  p('fixture.dart:32:14 flow_list_earlier_declarator__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:40:13 ctxListenE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

Future<void> flow_list_earlier_declarator__listen() async {
  p('fixture.dart:47:14 flow_list_earlier_declarator__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:52:68 func-lit');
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
  p('fixture.dart:64:13 ctxListenAE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

Future<void> flow_list_earlier_declarator__listen_async() async {
  p('fixture.dart:71:14 flow_list_earlier_declarator__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:76:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_list_earlier_declarator__awaitfor() async {
  p('fixture.dart:88:14 flow_list_earlier_declarator__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    var x = ctxSrc, y = x + 20;
    ctxGot = y;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:101:13 ctxAwaitC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:108:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:115:13 ctxThenC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:122:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:130:13 ctxListenC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:137:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:142:68 func-lit');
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
  p('fixture.dart:154:13 ctxListenAC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:161:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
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
  p('fixture.dart:178:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    var x = 10, y = x + 20;
    ctxGot = y;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__await': flow_list_earlier_declarator__await, 'flow_list_earlier_declarator__then': flow_list_earlier_declarator__then, 'flow_list_earlier_declarator__listen': flow_list_earlier_declarator__listen, 'flow_list_earlier_declarator__listen_async': flow_list_earlier_declarator__listen_async, 'flow_list_earlier_declarator__awaitfor': flow_list_earlier_declarator__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
