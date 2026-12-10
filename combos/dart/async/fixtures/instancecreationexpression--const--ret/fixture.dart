import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Csflow_const_arg__await {
  final int n;
  const Csflow_const_arg__await(this.n);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__await(-5).n + a;
  return r;
}

Future<void> flow_const_arg__await() async {
  p('fixture.dart:24:14 flow_const_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Csflow_const_arg__then {
  final int n;
  const Csflow_const_arg__then(this.n);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__then(-5).n + a;
  return r;
}

Future<void> flow_const_arg__then() async {
  p('fixture.dart:44:14 flow_const_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Csflow_const_arg__listen {
  final int n;
  const Csflow_const_arg__listen(this.n);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__listen(-5).n + a;
  return r;
}

Future<void> flow_const_arg__listen() async {
  p('fixture.dart:65:14 flow_const_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:70:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Csflow_const_arg__listen_async {
  final int n;
  const Csflow_const_arg__listen_async(this.n);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:87:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__listen_async(-5).n + a;
  return r;
}

Future<void> flow_const_arg__listen_async() async {
  p('fixture.dart:95:14 flow_const_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Csflow_const_arg__awaitfor {
  final int n;
  const Csflow_const_arg__awaitfor(this.n);
}

Future<void> flow_const_arg__awaitfor() async {
  p('fixture.dart:117:14 flow_const_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__awaitfor(-5).n + a;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Csctrl_1__await {
  final int n;
  const Csctrl_1__await(this.n);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__await(-5).n + a;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Csctrl_1__then {
  final int n;
  const Csctrl_1__then(this.n);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__then(-5).n + a;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Csctrl_1__listen {
  final int n;
  const Csctrl_1__listen(this.n);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__listen(-5).n + a;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:190:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Csctrl_1__listen_async {
  final int n;
  const Csctrl_1__listen_async(this.n);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__listen_async(-5).n + a;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:215:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Csctrl_1__awaitfor {
  final int n;
  const Csctrl_1__awaitfor(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:237:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__awaitfor(-5).n + a;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg__await': flow_const_arg__await, 'flow_const_arg__then': flow_const_arg__then, 'flow_const_arg__listen': flow_const_arg__listen, 'flow_const_arg__listen_async': flow_const_arg__listen_async, 'flow_const_arg__awaitfor': flow_const_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
