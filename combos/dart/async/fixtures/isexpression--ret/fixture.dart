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
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__await() async {
  p('fixture.dart:20:14 flow_type_test__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:27:13 ctxThenI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__then() async {
  p('fixture.dart:36:14 flow_type_test__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:44:13 ctxListenI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__listen() async {
  p('fixture.dart:53:14 flow_type_test__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:58:68 func-lit');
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
  p('fixture.dart:70:13 ctxListenAI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> flow_type_test__listen_async() async {
  p('fixture.dart:79:14 flow_type_test__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:84:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_type_test__awaitfor() async {
  p('fixture.dart:96:14 flow_type_test__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final Object o1 = ctxSrc >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:111:13 ctxAwaitC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:120:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:127:13 ctxThenC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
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
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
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
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  return r;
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
    final u = ctxSrc;
    final Object o1 = 10 >= 0 ? 7 : 'n';
    final Object o2 = [7, 'n'][20 & 1];
    final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_type_test__await': flow_type_test__await, 'flow_type_test__then': flow_type_test__then, 'flow_type_test__listen': flow_type_test__listen, 'flow_type_test__listen_async': flow_type_test__listen_async, 'flow_type_test__awaitfor': flow_type_test__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
