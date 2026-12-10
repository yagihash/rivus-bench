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
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__await() async {
  p('fixture.dart:20:14 flow_entry_value__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__then() async {
  p('fixture.dart:36:14 flow_entry_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__listen() async {
  p('fixture.dart:53:14 flow_entry_value__listen');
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
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_value__listen_async() async {
  p('fixture.dart:79:14 flow_entry_value__listen_async');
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

Future<void> flow_entry_value__awaitfor() async {
  p('fixture.dart:96:14 flow_entry_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: 0};
    ctxGot = m[k & 1] ?? -5;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:111:13 ctxAwaitI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__await() async {
  p('fixture.dart:120:14 flow_entry_lookup__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:127:13 ctxThenI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__then() async {
  p('fixture.dart:136:14 flow_entry_lookup__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:144:13 ctxListenI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__listen() async {
  p('fixture.dart:153:14 flow_entry_lookup__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:158:68 func-lit');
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
  p('fixture.dart:170:13 ctxListenAI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> flow_entry_lookup__listen_async() async {
  p('fixture.dart:179:14 flow_entry_lookup__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:184:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_entry_lookup__awaitfor() async {
  p('fixture.dart:196:14 flow_entry_lookup__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final m = {0: a, 1: 0};
    ctxGot = m[k & 1] ?? -5;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:211:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:220:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:227:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:236:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:244:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:253:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:258:68 func-lit');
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
  p('fixture.dart:270:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  return m[k & 1] ?? -5;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:279:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:284:68 func-lit');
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
  p('fixture.dart:296:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final m = {0: a, 1: 0};
    ctxGot = m[k & 1] ?? -5;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_entry_value__await': flow_entry_value__await, 'flow_entry_value__then': flow_entry_value__then, 'flow_entry_value__listen': flow_entry_value__listen, 'flow_entry_value__listen_async': flow_entry_value__listen_async, 'flow_entry_value__awaitfor': flow_entry_value__awaitfor, 'flow_entry_lookup__await': flow_entry_lookup__await, 'flow_entry_lookup__then': flow_entry_lookup__then, 'flow_entry_lookup__listen': flow_entry_lookup__listen, 'flow_entry_lookup__listen_async': flow_entry_lookup__listen_async, 'flow_entry_lookup__awaitfor': flow_entry_lookup__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
