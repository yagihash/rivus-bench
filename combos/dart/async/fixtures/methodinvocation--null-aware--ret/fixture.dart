import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__await {
  int m(int a) {
    p('fixture.dart:12:7 Fxflow_null_aware_arg__await.m');
    return a;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__await();
  final Fxflow_null_aware_arg__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__await() async {
  p('fixture.dart:29:14 flow_null_aware_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__then {
  int m(int a) {
    p('fixture.dart:37:7 Fxflow_null_aware_arg__then.m');
    return a;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:13 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__then();
  final Fxflow_null_aware_arg__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__then() async {
  p('fixture.dart:54:14 flow_null_aware_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_null_aware_arg__listen {
  int m(int a) {
    p('fixture.dart:63:7 Fxflow_null_aware_arg__listen.m');
    return a;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:69:13 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__listen();
  final Fxflow_null_aware_arg__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__listen() async {
  p('fixture.dart:80:14 flow_null_aware_arg__listen');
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

class Fxflow_null_aware_arg__listen_async {
  int m(int a) {
    p('fixture.dart:98:7 Fxflow_null_aware_arg__listen_async.m');
    return a;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:104:13 ctxListenAE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__listen_async();
  final Fxflow_null_aware_arg__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__listen_async() async {
  p('fixture.dart:115:14 flow_null_aware_arg__listen_async');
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

class Fxflow_null_aware_arg__awaitfor {
  int m(int a) {
    p('fixture.dart:133:7 Fxflow_null_aware_arg__awaitfor.m');
    return a;
  }
}

Future<void> flow_null_aware_arg__awaitfor() async {
  p('fixture.dart:139:14 flow_null_aware_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__awaitfor();
    final Fxflow_null_aware_arg__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

class Fxflow_null_aware_cond__await {
  int m(int a) {
    p('fixture.dart:157:7 Fxflow_null_aware_cond__await.m');
    return a;
  }
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:163:13 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__await();
  final Fxflow_null_aware_cond__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:174:14 flow_null_aware_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__then {
  int m(int a) {
    p('fixture.dart:182:7 Fxflow_null_aware_cond__then.m');
    return a;
  }
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:188:13 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__then();
  final Fxflow_null_aware_cond__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:199:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Fxflow_null_aware_cond__listen {
  int m(int a) {
    p('fixture.dart:208:7 Fxflow_null_aware_cond__listen.m');
    return a;
  }
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:214:13 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__listen();
  final Fxflow_null_aware_cond__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:225:14 flow_null_aware_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_null_aware_cond__listen_async {
  int m(int a) {
    p('fixture.dart:243:7 Fxflow_null_aware_cond__listen_async.m');
    return a;
  }
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:249:13 ctxListenAI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__listen_async();
  final Fxflow_null_aware_cond__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:260:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_null_aware_cond__awaitfor {
  int m(int a) {
    p('fixture.dart:278:7 Fxflow_null_aware_cond__awaitfor.m');
    return a;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:284:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__awaitfor();
    final Fxflow_null_aware_cond__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

class Fxctrl_1__await {
  int m(int a) {
    p('fixture.dart:302:7 Fxctrl_1__await.m');
    return a;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:308:13 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__await();
  final Fxctrl_1__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:319:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__then {
  int m(int a) {
    p('fixture.dart:327:7 Fxctrl_1__then.m');
    return a;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:333:13 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__then();
  final Fxctrl_1__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:344:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fxctrl_1__listen {
  int m(int a) {
    p('fixture.dart:353:7 Fxctrl_1__listen.m');
    return a;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:359:13 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__listen();
  final Fxctrl_1__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:370:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:375:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__listen_async {
  int m(int a) {
    p('fixture.dart:388:7 Fxctrl_1__listen_async.m');
    return a;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:394:13 ctxListenAC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__listen_async();
  final Fxctrl_1__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:405:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:410:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__awaitfor {
  int m(int a) {
    p('fixture.dart:423:7 Fxctrl_1__awaitfor.m');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:429:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__awaitfor();
    final Fxctrl_1__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__await': flow_null_aware_arg__await, 'flow_null_aware_arg__then': flow_null_aware_arg__then, 'flow_null_aware_arg__listen': flow_null_aware_arg__listen, 'flow_null_aware_arg__listen_async': flow_null_aware_arg__listen_async, 'flow_null_aware_arg__awaitfor': flow_null_aware_arg__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
