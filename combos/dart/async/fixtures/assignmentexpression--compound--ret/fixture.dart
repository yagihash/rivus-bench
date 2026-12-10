import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__await {
  int v = 0;
  Cpflow_operator_arg__await operator +(int by) {
    p('fixture.dart:13:39 Cpflow_operator_arg__await.+');
    return Cpflow_operator_arg__await()..v = v + by;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__await();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__await() async {
  p('fixture.dart:30:14 flow_operator_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Cpflow_operator_arg__then {
  int v = 0;
  Cpflow_operator_arg__then operator +(int by) {
    p('fixture.dart:39:38 Cpflow_operator_arg__then.+');
    return Cpflow_operator_arg__then()..v = v + by;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:13 ctxThenE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__then();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__then() async {
  p('fixture.dart:56:14 flow_operator_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Cpflow_operator_arg__listen {
  int v = 0;
  Cpflow_operator_arg__listen operator +(int by) {
    p('fixture.dart:66:40 Cpflow_operator_arg__listen.+');
    return Cpflow_operator_arg__listen()..v = v + by;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxListenE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__listen();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__listen() async {
  p('fixture.dart:83:14 flow_operator_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Cpflow_operator_arg__listen_async {
  int v = 0;
  Cpflow_operator_arg__listen_async operator +(int by) {
    p('fixture.dart:102:46 Cpflow_operator_arg__listen_async.+');
    return Cpflow_operator_arg__listen_async()..v = v + by;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:108:13 ctxListenAE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__listen_async();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> flow_operator_arg__listen_async() async {
  p('fixture.dart:119:14 flow_operator_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:124:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Cpflow_operator_arg__awaitfor {
  int v = 0;
  Cpflow_operator_arg__awaitfor operator +(int by) {
    p('fixture.dart:138:42 Cpflow_operator_arg__awaitfor.+');
    return Cpflow_operator_arg__awaitfor()..v = v + by;
  }
}

Future<void> flow_operator_arg__awaitfor() async {
  p('fixture.dart:144:14 flow_operator_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__awaitfor();
    b.v = 20;
    b += a;
    final r = b.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Cpctrl_1__await {
  int v = 0;
  Cpctrl_1__await operator +(int by) {
    p('fixture.dart:163:28 Cpctrl_1__await.+');
    return Cpctrl_1__await()..v = v + by;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:169:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__await();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:180:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Cpctrl_1__then {
  int v = 0;
  Cpctrl_1__then operator +(int by) {
    p('fixture.dart:189:27 Cpctrl_1__then.+');
    return Cpctrl_1__then()..v = v + by;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__then();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:206:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Cpctrl_1__listen {
  int v = 0;
  Cpctrl_1__listen operator +(int by) {
    p('fixture.dart:216:29 Cpctrl_1__listen.+');
    return Cpctrl_1__listen()..v = v + by;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:222:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__listen();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:233:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Cpctrl_1__listen_async {
  int v = 0;
  Cpctrl_1__listen_async operator +(int by) {
    p('fixture.dart:252:35 Cpctrl_1__listen_async.+');
    return Cpctrl_1__listen_async()..v = v + by;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:258:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__listen_async();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:269:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:274:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Cpctrl_1__awaitfor {
  int v = 0;
  Cpctrl_1__awaitfor operator +(int by) {
    p('fixture.dart:288:31 Cpctrl_1__awaitfor.+');
    return Cpctrl_1__awaitfor()..v = v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:294:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__awaitfor();
    b.v = 20;
    b += a;
    final r = b.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__await': flow_operator_arg__await, 'flow_operator_arg__then': flow_operator_arg__then, 'flow_operator_arg__listen': flow_operator_arg__listen, 'flow_operator_arg__listen_async': flow_operator_arg__listen_async, 'flow_operator_arg__awaitfor': flow_operator_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
