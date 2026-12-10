import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__await {
  final int n;
  Dshflow_static_field__await(this.n);
  static Dshflow_static_field__await last = Dshflow_static_field__await(0);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__await.last = Dshflow_static_field__await(a);
  final Dshflow_static_field__await b = .last;
  return b.n;
}

Future<void> flow_static_field__await() async {
  p('fixture.dart:26:14 flow_static_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Dshflow_static_field__then {
  final int n;
  Dshflow_static_field__then(this.n);
  static Dshflow_static_field__then last = Dshflow_static_field__then(0);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__then.last = Dshflow_static_field__then(a);
  final Dshflow_static_field__then b = .last;
  return b.n;
}

Future<void> flow_static_field__then() async {
  p('fixture.dart:48:14 flow_static_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Dshflow_static_field__listen {
  final int n;
  Dshflow_static_field__listen(this.n);
  static Dshflow_static_field__listen last = Dshflow_static_field__listen(0);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__listen.last = Dshflow_static_field__listen(a);
  final Dshflow_static_field__listen b = .last;
  return b.n;
}

Future<void> flow_static_field__listen() async {
  p('fixture.dart:71:14 flow_static_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:76:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Dshflow_static_field__listen_async {
  final int n;
  Dshflow_static_field__listen_async(this.n);
  static Dshflow_static_field__listen_async last = Dshflow_static_field__listen_async(0);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:94:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__listen_async.last = Dshflow_static_field__listen_async(a);
  final Dshflow_static_field__listen_async b = .last;
  return b.n;
}

Future<void> flow_static_field__listen_async() async {
  p('fixture.dart:103:14 flow_static_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:108:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Dshflow_static_field__awaitfor {
  final int n;
  Dshflow_static_field__awaitfor(this.n);
  static Dshflow_static_field__awaitfor last = Dshflow_static_field__awaitfor(0);
}

Future<void> flow_static_field__awaitfor() async {
  p('fixture.dart:126:14 flow_static_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__awaitfor.last = Dshflow_static_field__awaitfor(a);
    final Dshflow_static_field__awaitfor b = .last;
    ctxGot = b.n;
  }
  sink(ctxGot);
}

class Dshctrl_1__await {
  final int n;
  Dshctrl_1__await(this.n);
  static Dshctrl_1__await last = Dshctrl_1__await(0);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:147:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__await.last = Dshctrl_1__await(a);
  final Dshctrl_1__await b = .last;
  return b.n;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:156:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__then {
  final int n;
  Dshctrl_1__then(this.n);
  static Dshctrl_1__then last = Dshctrl_1__then(0);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:169:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__then.last = Dshctrl_1__then(a);
  final Dshctrl_1__then b = .last;
  return b.n;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:178:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Dshctrl_1__listen {
  final int n;
  Dshctrl_1__listen(this.n);
  static Dshctrl_1__listen last = Dshctrl_1__listen(0);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:192:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__listen.last = Dshctrl_1__listen(a);
  final Dshctrl_1__listen b = .last;
  return b.n;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:201:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:206:68 func-lit');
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
  static Dshctrl_1__listen_async last = Dshctrl_1__listen_async(0);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:224:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__listen_async.last = Dshctrl_1__listen_async(a);
  final Dshctrl_1__listen_async b = .last;
  return b.n;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:233:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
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
  static Dshctrl_1__awaitfor last = Dshctrl_1__awaitfor(0);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:256:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__awaitfor.last = Dshctrl_1__awaitfor(a);
    final Dshctrl_1__awaitfor b = .last;
    ctxGot = b.n;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__await': flow_static_field__await, 'flow_static_field__then': flow_static_field__then, 'flow_static_field__listen': flow_static_field__listen, 'flow_static_field__listen_async': flow_static_field__listen_async, 'flow_static_field__awaitfor': flow_static_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
