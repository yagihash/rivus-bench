import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__await {
  int v = 0;
}

extension EoExtflow_extension_override_getter__await on Eoflow_extension_override_getter__await {
  int get peek {
    p('fixture.dart:16:11 EoExtflow_extension_override_getter__await.peek');
    return v;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__await();
  b.v = a;
  final r = EoExtflow_extension_override_getter__await(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__await() async {
  p('fixture.dart:32:14 flow_extension_override_getter__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__then {
  int v = 0;
}

extension EoExtflow_extension_override_getter__then on Eoflow_extension_override_getter__then {
  int get peek {
    p('fixture.dart:44:11 EoExtflow_extension_override_getter__then.peek');
    return v;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:50:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__then();
  b.v = a;
  final r = EoExtflow_extension_override_getter__then(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__then() async {
  p('fixture.dart:60:14 flow_extension_override_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Eoflow_extension_override_getter__listen {
  int v = 0;
}

extension EoExtflow_extension_override_getter__listen on Eoflow_extension_override_getter__listen {
  int get peek {
    p('fixture.dart:73:11 EoExtflow_extension_override_getter__listen.peek');
    return v;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:79:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__listen();
  b.v = a;
  final r = EoExtflow_extension_override_getter__listen(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__listen() async {
  p('fixture.dart:89:14 flow_extension_override_getter__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:94:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Eoflow_extension_override_getter__listen_async {
  int v = 0;
}

extension EoExtflow_extension_override_getter__listen_async on Eoflow_extension_override_getter__listen_async {
  int get peek {
    p('fixture.dart:111:11 EoExtflow_extension_override_getter__listen_async.peek');
    return v;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:117:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__listen_async();
  b.v = a;
  final r = EoExtflow_extension_override_getter__listen_async(b).peek;
  return r;
}

Future<void> flow_extension_override_getter__listen_async() async {
  p('fixture.dart:127:14 flow_extension_override_getter__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:132:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Eoflow_extension_override_getter__awaitfor {
  int v = 0;
}

extension EoExtflow_extension_override_getter__awaitfor on Eoflow_extension_override_getter__awaitfor {
  int get peek {
    p('fixture.dart:149:11 EoExtflow_extension_override_getter__awaitfor.peek');
    return v;
  }
}

Future<void> flow_extension_override_getter__awaitfor() async {
  p('fixture.dart:155:14 flow_extension_override_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__awaitfor();
    b.v = a;
    final r = EoExtflow_extension_override_getter__awaitfor(b).peek;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Eoctrl_1__await {
  int v = 0;
}

extension EoExtctrl_1__await on Eoctrl_1__await {
  int get peek {
    p('fixture.dart:176:11 EoExtctrl_1__await.peek');
    return v;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:182:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__await();
  b.v = a;
  final r = EoExtctrl_1__await(b).peek;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:192:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Eoctrl_1__then {
  int v = 0;
}

extension EoExtctrl_1__then on Eoctrl_1__then {
  int get peek {
    p('fixture.dart:204:11 EoExtctrl_1__then.peek');
    return v;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:210:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__then();
  b.v = a;
  final r = EoExtctrl_1__then(b).peek;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:220:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Eoctrl_1__listen {
  int v = 0;
}

extension EoExtctrl_1__listen on Eoctrl_1__listen {
  int get peek {
    p('fixture.dart:233:11 EoExtctrl_1__listen.peek');
    return v;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:239:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__listen();
  b.v = a;
  final r = EoExtctrl_1__listen(b).peek;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:249:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:254:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Eoctrl_1__listen_async {
  int v = 0;
}

extension EoExtctrl_1__listen_async on Eoctrl_1__listen_async {
  int get peek {
    p('fixture.dart:271:11 EoExtctrl_1__listen_async.peek');
    return v;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:277:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__listen_async();
  b.v = a;
  final r = EoExtctrl_1__listen_async(b).peek;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:287:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:292:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Eoctrl_1__awaitfor {
  int v = 0;
}

extension EoExtctrl_1__awaitfor on Eoctrl_1__awaitfor {
  int get peek {
    p('fixture.dart:309:11 EoExtctrl_1__awaitfor.peek');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:315:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__awaitfor();
    b.v = a;
    final r = EoExtctrl_1__awaitfor(b).peek;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__await': flow_extension_override_getter__await, 'flow_extension_override_getter__then': flow_extension_override_getter__then, 'flow_extension_override_getter__listen': flow_extension_override_getter__listen, 'flow_extension_override_getter__listen_async': flow_extension_override_getter__listen_async, 'flow_extension_override_getter__awaitfor': flow_extension_override_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
