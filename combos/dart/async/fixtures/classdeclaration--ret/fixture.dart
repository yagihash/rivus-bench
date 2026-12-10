import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg__await {
  int give(int v) {
    p('fixture.dart:12:7 Heldflow_class_method_arg__await.give');
    return v;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__await();
  final r = h.give(a);
  return r;
}

Future<void> flow_class_method_arg__await() async {
  p('fixture.dart:27:14 flow_class_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Heldflow_class_method_arg__then {
  int give(int v) {
    p('fixture.dart:35:7 Heldflow_class_method_arg__then.give');
    return v;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__then();
  final r = h.give(a);
  return r;
}

Future<void> flow_class_method_arg__then() async {
  p('fixture.dart:50:14 flow_class_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Heldflow_class_method_arg__listen {
  int give(int v) {
    p('fixture.dart:59:7 Heldflow_class_method_arg__listen.give');
    return v;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__listen();
  final r = h.give(a);
  return r;
}

Future<void> flow_class_method_arg__listen() async {
  p('fixture.dart:74:14 flow_class_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:79:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Heldflow_class_method_arg__listen_async {
  int give(int v) {
    p('fixture.dart:92:7 Heldflow_class_method_arg__listen_async.give');
    return v;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:98:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__listen_async();
  final r = h.give(a);
  return r;
}

Future<void> flow_class_method_arg__listen_async() async {
  p('fixture.dart:107:14 flow_class_method_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:112:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Heldflow_class_method_arg__awaitfor {
  int give(int v) {
    p('fixture.dart:125:7 Heldflow_class_method_arg__awaitfor.give');
    return v;
  }
}

Future<void> flow_class_method_arg__awaitfor() async {
  p('fixture.dart:131:14 flow_class_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__awaitfor();
    final r = h.give(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Heldctrl_1__await {
  int give(int v) {
    p('fixture.dart:147:7 Heldctrl_1__await.give');
    return v;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:153:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__await();
  final r = h.give(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Heldctrl_1__then {
  int give(int v) {
    p('fixture.dart:170:7 Heldctrl_1__then.give');
    return v;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__then();
  final r = h.give(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Heldctrl_1__listen {
  int give(int v) {
    p('fixture.dart:194:7 Heldctrl_1__listen.give');
    return v;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:200:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__listen();
  final r = h.give(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Heldctrl_1__listen_async {
  int give(int v) {
    p('fixture.dart:227:7 Heldctrl_1__listen_async.give');
    return v;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:233:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__listen_async();
  final r = h.give(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Heldctrl_1__awaitfor {
  int give(int v) {
    p('fixture.dart:260:7 Heldctrl_1__awaitfor.give');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:266:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__awaitfor();
    final r = h.give(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg__await': flow_class_method_arg__await, 'flow_class_method_arg__then': flow_class_method_arg__then, 'flow_class_method_arg__listen': flow_class_method_arg__listen, 'flow_class_method_arg__listen_async': flow_class_method_arg__listen_async, 'flow_class_method_arg__awaitfor': flow_class_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
