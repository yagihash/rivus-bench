import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Shadeflow_enum_values_select__await { lo, hi }

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:13:14 ctxAwaitI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__await.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__await() async {
  p('fixture.dart:21:14 flow_enum_values_select__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

enum Shadeflow_enum_values_select__then { lo, hi }

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__then.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__then() async {
  p('fixture.dart:37:14 flow_enum_values_select__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

enum Shadeflow_enum_values_select__listen { lo, hi }

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__listen.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__listen() async {
  p('fixture.dart:54:14 flow_enum_values_select__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:59:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Shadeflow_enum_values_select__listen_async { lo, hi }

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:72:14 ctxListenAI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__listen_async.values[a & 1].index;
  sink(r);
}

Future<void> flow_enum_values_select__listen_async() async {
  p('fixture.dart:80:14 flow_enum_values_select__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Shadeflow_enum_values_select__awaitfor { lo, hi }

Future<void> flow_enum_values_select__awaitfor() async {
  p('fixture.dart:98:14 flow_enum_values_select__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Shadeflow_enum_values_select__awaitfor.values[a & 1].index;
    sink(r);
  }
}

enum Shadectrl_1__await { lo, hi }

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:112:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__await.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:120:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

enum Shadectrl_1__then { lo, hi }

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:128:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__then.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:136:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

enum Shadectrl_1__listen { lo, hi }

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:145:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__listen.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:153:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:158:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Shadectrl_1__listen_async { lo, hi }

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:171:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__listen_async.values[a & 1].index;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:179:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:184:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Shadectrl_1__awaitfor { lo, hi }

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:197:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Shadectrl_1__awaitfor.values[a & 1].index;
    sink(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_values_select__await': flow_enum_values_select__await, 'flow_enum_values_select__then': flow_enum_values_select__then, 'flow_enum_values_select__listen': flow_enum_values_select__listen, 'flow_enum_values_select__listen_async': flow_enum_values_select__listen_async, 'flow_enum_values_select__awaitfor': flow_enum_values_select__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
