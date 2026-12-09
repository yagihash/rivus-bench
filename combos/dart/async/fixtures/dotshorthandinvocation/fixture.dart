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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__await b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__await() async {
  p('fixture.dart:29:14 flow_static_call__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Dshflow_static_call__then {
  final int n;
  Dshflow_static_call__then(this.n);
  static Dshflow_static_call__then make(int n) {
    p('fixture.dart:38:36 Dshflow_static_call__then.make');
    final r = Dshflow_static_call__then(n);
    return r;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__then b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__then() async {
  p('fixture.dart:53:14 flow_static_call__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Dshflow_static_call__listen {
  final int n;
  Dshflow_static_call__listen(this.n);
  static Dshflow_static_call__listen make(int n) {
    p('fixture.dart:63:38 Dshflow_static_call__listen.make');
    final r = Dshflow_static_call__listen(n);
    return r;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__listen b = .make(a);
  sink(b.n);
}

Future<void> flow_static_call__listen() async {
  p('fixture.dart:78:14 flow_static_call__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call__awaitfor {
  final int n;
  Dshflow_static_call__awaitfor(this.n);
  static Dshflow_static_call__awaitfor make(int n) {
    p('fixture.dart:97:40 Dshflow_static_call__awaitfor.make');
    final r = Dshflow_static_call__awaitfor(n);
    return r;
  }
}

Future<void> flow_static_call__awaitfor() async {
  p('fixture.dart:104:14 flow_static_call__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__awaitfor b = .make(a);
    sink(b.n);
  }
}

class Dshctrl_1__await {
  final int n;
  Dshctrl_1__await(this.n);
  static Dshctrl_1__await make(int n) {
    p('fixture.dart:119:27 Dshctrl_1__await.make');
    final r = Dshctrl_1__await(n);
    return r;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__await b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Dshctrl_1__then {
  final int n;
  Dshctrl_1__then(this.n);
  static Dshctrl_1__then make(int n) {
    p('fixture.dart:143:26 Dshctrl_1__then.make');
    final r = Dshctrl_1__then(n);
    return r;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__then b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:158:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Dshctrl_1__listen {
  final int n;
  Dshctrl_1__listen(this.n);
  static Dshctrl_1__listen make(int n) {
    p('fixture.dart:168:28 Dshctrl_1__listen.make');
    final r = Dshctrl_1__listen(n);
    return r;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:175:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__listen b = .make(a);
  sink(b.n);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:183:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:188:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_1__awaitfor {
  final int n;
  Dshctrl_1__awaitfor(this.n);
  static Dshctrl_1__awaitfor make(int n) {
    p('fixture.dart:202:30 Dshctrl_1__awaitfor.make');
    final r = Dshctrl_1__awaitfor(n);
    return r;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:209:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__awaitfor b = .make(a);
    sink(b.n);
  }
}

class Dshflow_static_call_string__await {
  final String n;
  Dshflow_static_call_string__await(this.n);
  static Dshflow_static_call_string__await make(String n) {
    p('fixture.dart:224:44 Dshflow_static_call_string__await.make');
    final r = Dshflow_static_call_string__await(n);
    return r;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__await b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__await() async {
  p('fixture.dart:239:14 flow_static_call_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Dshflow_static_call_string__then {
  final String n;
  Dshflow_static_call_string__then(this.n);
  static Dshflow_static_call_string__then make(String n) {
    p('fixture.dart:248:43 Dshflow_static_call_string__then.make');
    final r = Dshflow_static_call_string__then(n);
    return r;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__then b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__then() async {
  p('fixture.dart:263:14 flow_static_call_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Dshflow_static_call_string__listen {
  final String n;
  Dshflow_static_call_string__listen(this.n);
  static Dshflow_static_call_string__listen make(String n) {
    p('fixture.dart:273:45 Dshflow_static_call_string__listen.make');
    final r = Dshflow_static_call_string__listen(n);
    return r;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:280:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__listen b = .make(a);
  sinkString(b.n);
}

Future<void> flow_static_call_string__listen() async {
  p('fixture.dart:288:14 flow_static_call_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:293:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_call_string__awaitfor {
  final String n;
  Dshflow_static_call_string__awaitfor(this.n);
  static Dshflow_static_call_string__awaitfor make(String n) {
    p('fixture.dart:307:47 Dshflow_static_call_string__awaitfor.make');
    final r = Dshflow_static_call_string__awaitfor(n);
    return r;
  }
}

Future<void> flow_static_call_string__awaitfor() async {
  p('fixture.dart:314:14 flow_static_call_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__awaitfor b = .make(a);
    sinkString(b.n);
  }
}

class Dshctrl_2__await {
  final String n;
  Dshctrl_2__await(this.n);
  static Dshctrl_2__await make(String n) {
    p('fixture.dart:329:27 Dshctrl_2__await.make');
    final r = Dshctrl_2__await(n);
    return r;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:336:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__await b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:344:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Dshctrl_2__then {
  final String n;
  Dshctrl_2__then(this.n);
  static Dshctrl_2__then make(String n) {
    p('fixture.dart:353:26 Dshctrl_2__then.make');
    final r = Dshctrl_2__then(n);
    return r;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:360:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__then b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:368:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Dshctrl_2__listen {
  final String n;
  Dshctrl_2__listen(this.n);
  static Dshctrl_2__listen make(String n) {
    p('fixture.dart:378:28 Dshctrl_2__listen.make');
    final r = Dshctrl_2__listen(n);
    return r;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__listen b = .make(a);
  sinkString(b.n);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:393:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:398:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_2__awaitfor {
  final String n;
  Dshctrl_2__awaitfor(this.n);
  static Dshctrl_2__awaitfor make(String n) {
    p('fixture.dart:412:30 Dshctrl_2__awaitfor.make');
    final r = Dshctrl_2__awaitfor(n);
    return r;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:419:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__awaitfor b = .make(a);
    sinkString(b.n);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__await': flow_static_call__await, 'flow_static_call__then': flow_static_call__then, 'flow_static_call__listen': flow_static_call__listen, 'flow_static_call__awaitfor': flow_static_call__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_static_call_string__await': flow_static_call_string__await, 'flow_static_call_string__then': flow_static_call_string__then, 'flow_static_call_string__listen': flow_static_call_string__listen, 'flow_static_call_string__awaitfor': flow_static_call_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
