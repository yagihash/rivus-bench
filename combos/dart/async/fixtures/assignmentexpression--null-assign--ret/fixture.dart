import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__await {
  int? _n;
  int? get n {
    p('fixture.dart:13:12 Fnflow_kept__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:17:7 Fnflow_kept__await.n');
    _n = x;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:13 ctxAwaitE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_kept__await() async {
  p('fixture.dart:36:14 flow_kept__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fnflow_kept__then {
  int? _n;
  int? get n {
    p('fixture.dart:45:12 Fnflow_kept__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:49:7 Fnflow_kept__then.n');
    _n = x;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxThenE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_kept__then() async {
  p('fixture.dart:68:14 flow_kept__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fnflow_kept__listen {
  int? _n;
  int? get n {
    p('fixture.dart:78:12 Fnflow_kept__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:82:7 Fnflow_kept__listen.n');
    _n = x;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:88:13 ctxListenE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_kept__listen() async {
  p('fixture.dart:101:14 flow_kept__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:106:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fnflow_kept__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:120:12 Fnflow_kept__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:124:7 Fnflow_kept__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept__awaitfor() async {
  p('fixture.dart:130:14 flow_kept__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    ctxGot = o.n ?? 0;
  }
  sink(ctxGot);
}

class Fnflow_cond__await {
  int? _n;
  int? get n {
    p('fixture.dart:151:12 Fnflow_cond__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:155:7 Fnflow_cond__await.n');
    _n = x;
  }
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:161:13 ctxAwaitI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_cond__await() async {
  p('fixture.dart:174:14 flow_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Fnflow_cond__then {
  int? _n;
  int? get n {
    p('fixture.dart:183:12 Fnflow_cond__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:187:7 Fnflow_cond__then.n');
    _n = x;
  }
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:193:13 ctxThenI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_cond__then() async {
  p('fixture.dart:206:14 flow_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Fnflow_cond__listen {
  int? _n;
  int? get n {
    p('fixture.dart:216:12 Fnflow_cond__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:220:7 Fnflow_cond__listen.n');
    _n = x;
  }
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:226:13 ctxListenI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_cond__listen() async {
  p('fixture.dart:239:14 flow_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:244:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fnflow_cond__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:258:12 Fnflow_cond__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:262:7 Fnflow_cond__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_cond__awaitfor() async {
  p('fixture.dart:268:14 flow_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    ctxGot = o.n ?? 0;
  }
  sink(ctxGot);
}

class Fnctrl_1__await {
  int? _n;
  int? get n {
    p('fixture.dart:289:12 Fnctrl_1__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:293:7 Fnctrl_1__await.n');
    _n = x;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:299:13 ctxAwaitC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:312:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fnctrl_1__then {
  int? _n;
  int? get n {
    p('fixture.dart:321:12 Fnctrl_1__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:325:7 Fnctrl_1__then.n');
    _n = x;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:331:13 ctxThenC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:344:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fnctrl_1__listen {
  int? _n;
  int? get n {
    p('fixture.dart:354:12 Fnctrl_1__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:358:7 Fnctrl_1__listen.n');
    _n = x;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:364:13 ctxListenC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:377:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:382:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fnctrl_1__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:396:12 Fnctrl_1__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:400:7 Fnctrl_1__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:406:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    ctxGot = o.n ?? 0;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__await': flow_kept__await, 'flow_kept__then': flow_kept__then, 'flow_kept__listen': flow_kept__listen, 'flow_kept__awaitfor': flow_kept__awaitfor, 'flow_cond__await': flow_cond__await, 'flow_cond__then': flow_cond__then, 'flow_cond__listen': flow_cond__listen, 'flow_cond__awaitfor': flow_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
