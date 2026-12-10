import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__await {
  final int n;
  Dshflow_static_call__await(this.n);
  static Dshflow_static_call__await make(int n) {
    p('fixture.dart:14:37 Dshflow_static_call__await.make');
    final r = Dshflow_static_call__await(n);
    return r;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__await b = .make(a);
  return b.n;
}

Future<void> flow_static_call__await() async {
  p('fixture.dart:29:14 flow_static_call__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__then {
  final int n;
  Dshflow_static_call__then(this.n);
  static Dshflow_static_call__then make(int n) {
    p('fixture.dart:39:36 Dshflow_static_call__then.make');
    final r = Dshflow_static_call__then(n);
    return r;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__then b = .make(a);
  return b.n;
}

Future<void> flow_static_call__then() async {
  p('fixture.dart:54:14 flow_static_call__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Dshflow_static_call__listen {
  final int n;
  Dshflow_static_call__listen(this.n);
  static Dshflow_static_call__listen make(int n) {
    p('fixture.dart:65:38 Dshflow_static_call__listen.make');
    final r = Dshflow_static_call__listen(n);
    return r;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__listen b = .make(a);
  return b.n;
}

Future<void> flow_static_call__listen() async {
  p('fixture.dart:80:14 flow_static_call__listen');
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

class Dshflow_static_call__listen_async {
  final int n;
  Dshflow_static_call__listen_async(this.n);
  static Dshflow_static_call__listen_async make(int n) {
    p('fixture.dart:100:44 Dshflow_static_call__listen_async.make');
    final r = Dshflow_static_call__listen_async(n);
    return r;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:107:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__listen_async b = .make(a);
  return b.n;
}

Future<void> flow_static_call__listen_async() async {
  p('fixture.dart:115:14 flow_static_call__listen_async');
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

class Dshflow_static_call__awaitfor {
  final int n;
  Dshflow_static_call__awaitfor(this.n);
  static Dshflow_static_call__awaitfor make(int n) {
    p('fixture.dart:135:40 Dshflow_static_call__awaitfor.make');
    final r = Dshflow_static_call__awaitfor(n);
    return r;
  }
}

Future<void> flow_static_call__awaitfor() async {
  p('fixture.dart:142:14 flow_static_call__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__awaitfor b = .make(a);
    ctxGot = b.n;
  }
  sink(ctxGot);
}

class Dshctrl_1__await {
  final int n;
  Dshctrl_1__await(this.n);
  static Dshctrl_1__await make(int n) {
    p('fixture.dart:159:27 Dshctrl_1__await.make');
    final r = Dshctrl_1__await(n);
    return r;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:166:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__await b = .make(a);
  return b.n;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__then {
  final int n;
  Dshctrl_1__then(this.n);
  static Dshctrl_1__then make(int n) {
    p('fixture.dart:184:26 Dshctrl_1__then.make');
    final r = Dshctrl_1__then(n);
    return r;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:191:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__then b = .make(a);
  return b.n;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Dshctrl_1__listen {
  final int n;
  Dshctrl_1__listen(this.n);
  static Dshctrl_1__listen make(int n) {
    p('fixture.dart:210:28 Dshctrl_1__listen.make');
    final r = Dshctrl_1__listen(n);
    return r;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:217:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__listen b = .make(a);
  return b.n;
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

class Dshctrl_1__listen_async {
  final int n;
  Dshctrl_1__listen_async(this.n);
  static Dshctrl_1__listen_async make(int n) {
    p('fixture.dart:245:34 Dshctrl_1__listen_async.make');
    final r = Dshctrl_1__listen_async(n);
    return r;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:252:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__listen_async b = .make(a);
  return b.n;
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

class Dshctrl_1__awaitfor {
  final int n;
  Dshctrl_1__awaitfor(this.n);
  static Dshctrl_1__awaitfor make(int n) {
    p('fixture.dart:280:30 Dshctrl_1__awaitfor.make');
    final r = Dshctrl_1__awaitfor(n);
    return r;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:287:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__awaitfor b = .make(a);
    ctxGot = b.n;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__await': flow_static_call__await, 'flow_static_call__then': flow_static_call__then, 'flow_static_call__listen': flow_static_call__listen, 'flow_static_call__listen_async': flow_static_call__listen_async, 'flow_static_call__awaitfor': flow_static_call__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
