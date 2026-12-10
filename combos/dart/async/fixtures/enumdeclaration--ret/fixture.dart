import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__await { lo, hi }

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:13:13 ctxAwaitI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__await.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__await() async {
  p('fixture.dart:21:14 flow_enum_values_select__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__then { lo, hi }

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:30:13 ctxThenI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__then.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__then() async {
  p('fixture.dart:38:14 flow_enum_values_select__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

enum Shadeflow_enum_values_select__listen { lo, hi }

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:48:13 ctxListenI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__listen.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__listen() async {
  p('fixture.dart:56:14 flow_enum_values_select__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:61:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Shadeflow_enum_values_select__listen_async { lo, hi }

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:75:13 ctxListenAI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__listen_async.values[a & 1].index;
  return r;
}

Future<void> flow_enum_values_select__listen_async() async {
  p('fixture.dart:83:14 flow_enum_values_select__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Shadeflow_enum_values_select__awaitfor { lo, hi }

Future<void> flow_enum_values_select__awaitfor() async {
  p('fixture.dart:102:14 flow_enum_values_select__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__awaitfor.values[a & 1].index;
    ctxGot = r;
  }
  sink(ctxGot);
}

enum Shadectrl_1__await { lo, hi }

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:118:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__await.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:126:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

enum Shadectrl_1__then { lo, hi }

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:135:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__then.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:143:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

enum Shadectrl_1__listen { lo, hi }

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:153:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__listen.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:161:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Shadectrl_1__listen_async { lo, hi }

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:180:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__listen_async.values[a & 1].index;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:188:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:193:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Shadectrl_1__awaitfor { lo, hi }

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:207:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__awaitfor.values[a & 1].index;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__await': flow_enum_values_select__await, 'flow_enum_values_select__then': flow_enum_values_select__then, 'flow_enum_values_select__listen': flow_enum_values_select__listen, 'flow_enum_values_select__listen_async': flow_enum_values_select__listen_async, 'flow_enum_values_select__awaitfor': flow_enum_values_select__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
