import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Wmflow_mixin_super_arg__await.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__await with Wmflow_mixin_super_arg__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__await();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__await() async {
  p('fixture.dart:29:14 flow_mixin_super_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:37:7 Wmflow_mixin_super_arg__then.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__then with Wmflow_mixin_super_arg__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__then();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__then() async {
  p('fixture.dart:54:14 flow_mixin_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:63:7 Wmflow_mixin_super_arg__listen.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__listen with Wmflow_mixin_super_arg__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:71:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__listen();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__listen() async {
  p('fixture.dart:80:14 flow_mixin_super_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Wmflow_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:98:7 Wmflow_mixin_super_arg__listen_async.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__listen_async with Wmflow_mixin_super_arg__listen_async {}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:106:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_super_arg__listen_async() async {
  p('fixture.dart:115:14 flow_mixin_super_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Wmflow_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:133:7 Wmflow_mixin_super_arg__awaitfor.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__awaitfor with Wmflow_mixin_super_arg__awaitfor {}

Future<void> flow_mixin_super_arg__awaitfor() async {
  p('fixture.dart:141:14 flow_mixin_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

mixin Wmctrl_1__await {
  int pass(int v) {
    p('fixture.dart:157:7 Wmctrl_1__await.pass');
    return v;
  }
}

class Whctrl_1__await with Wmctrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:165:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__await();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

mixin Wmctrl_1__then {
  int pass(int v) {
    p('fixture.dart:182:7 Wmctrl_1__then.pass');
    return v;
  }
}

class Whctrl_1__then with Wmctrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:190:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__then();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

mixin Wmctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:208:7 Wmctrl_1__listen.pass');
    return v;
  }
}

class Whctrl_1__listen with Wmctrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:216:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__listen();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Wmctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:243:7 Wmctrl_1__listen_async.pass');
    return v;
  }
}

class Whctrl_1__listen_async with Wmctrl_1__listen_async {}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:251:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Wmctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:278:7 Wmctrl_1__awaitfor.pass');
    return v;
  }
}

class Whctrl_1__awaitfor with Wmctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:286:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__await': flow_mixin_super_arg__await, 'flow_mixin_super_arg__then': flow_mixin_super_arg__then, 'flow_mixin_super_arg__listen': flow_mixin_super_arg__listen, 'flow_mixin_super_arg__listen_async': flow_mixin_super_arg__listen_async, 'flow_mixin_super_arg__awaitfor': flow_mixin_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
