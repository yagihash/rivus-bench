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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__await.last = Dshflow_static_field__await(a);
  final Dshflow_static_field__await b = .last;
  sink(b.n);
}

Future<void> flow_static_field__await() async {
  p('fixture.dart:26:14 flow_static_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Dshflow_static_field__then {
  final int n;
  Dshflow_static_field__then(this.n);
  static Dshflow_static_field__then last = Dshflow_static_field__then(0);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__then.last = Dshflow_static_field__then(a);
  final Dshflow_static_field__then b = .last;
  sink(b.n);
}

Future<void> flow_static_field__then() async {
  p('fixture.dart:47:14 flow_static_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Dshflow_static_field__listen {
  final int n;
  Dshflow_static_field__listen(this.n);
  static Dshflow_static_field__listen last = Dshflow_static_field__listen(0);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__listen.last = Dshflow_static_field__listen(a);
  final Dshflow_static_field__listen b = .last;
  sink(b.n);
}

Future<void> flow_static_field__listen() async {
  p('fixture.dart:69:14 flow_static_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:74:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_field__listen_async {
  final int n;
  Dshflow_static_field__listen_async(this.n);
  static Dshflow_static_field__listen_async last = Dshflow_static_field__listen_async(0);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:91:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__listen_async.last = Dshflow_static_field__listen_async(a);
  final Dshflow_static_field__listen_async b = .last;
  sink(b.n);
}

Future<void> flow_static_field__listen_async() async {
  p('fixture.dart:100:14 flow_static_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:105:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_field__awaitfor {
  final int n;
  Dshflow_static_field__awaitfor(this.n);
  static Dshflow_static_field__awaitfor last = Dshflow_static_field__awaitfor(0);
}

Future<void> flow_static_field__awaitfor() async {
  p('fixture.dart:122:14 flow_static_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__awaitfor.last = Dshflow_static_field__awaitfor(a);
    final Dshflow_static_field__awaitfor b = .last;
    sink(b.n);
  }
}

class Dshctrl_1__await {
  final int n;
  Dshctrl_1__await(this.n);
  static Dshctrl_1__await last = Dshctrl_1__await(0);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:141:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__await.last = Dshctrl_1__await(a);
  final Dshctrl_1__await b = .last;
  sink(b.n);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Dshctrl_1__then {
  final int n;
  Dshctrl_1__then(this.n);
  static Dshctrl_1__then last = Dshctrl_1__then(0);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:162:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__then.last = Dshctrl_1__then(a);
  final Dshctrl_1__then b = .last;
  sink(b.n);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Dshctrl_1__listen {
  final int n;
  Dshctrl_1__listen(this.n);
  static Dshctrl_1__listen last = Dshctrl_1__listen(0);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:184:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__listen.last = Dshctrl_1__listen(a);
  final Dshctrl_1__listen b = .last;
  sink(b.n);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:193:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:198:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_1__listen_async {
  final int n;
  Dshctrl_1__listen_async(this.n);
  static Dshctrl_1__listen_async last = Dshctrl_1__listen_async(0);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:215:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__listen_async.last = Dshctrl_1__listen_async(a);
  final Dshctrl_1__listen_async b = .last;
  sink(b.n);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:224:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:229:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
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
  static Dshctrl_1__awaitfor last = Dshctrl_1__awaitfor(0);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:246:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__awaitfor.last = Dshctrl_1__awaitfor(a);
    final Dshctrl_1__awaitfor b = .last;
    sink(b.n);
  }
}

class Dshflow_static_field_string__await {
  final String n;
  Dshflow_static_field_string__await(this.n);
  static Dshflow_static_field_string__await last = Dshflow_static_field_string__await("");
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:265:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__await.last = Dshflow_static_field_string__await(a);
  final Dshflow_static_field_string__await b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__await() async {
  p('fixture.dart:274:14 flow_static_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Dshflow_static_field_string__then {
  final String n;
  Dshflow_static_field_string__then(this.n);
  static Dshflow_static_field_string__then last = Dshflow_static_field_string__then("");
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:286:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__then.last = Dshflow_static_field_string__then(a);
  final Dshflow_static_field_string__then b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__then() async {
  p('fixture.dart:295:14 flow_static_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Dshflow_static_field_string__listen {
  final String n;
  Dshflow_static_field_string__listen(this.n);
  static Dshflow_static_field_string__listen last = Dshflow_static_field_string__listen("");
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:308:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__listen.last = Dshflow_static_field_string__listen(a);
  final Dshflow_static_field_string__listen b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__listen() async {
  p('fixture.dart:317:14 flow_static_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:322:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_field_string__listen_async {
  final String n;
  Dshflow_static_field_string__listen_async(this.n);
  static Dshflow_static_field_string__listen_async last = Dshflow_static_field_string__listen_async("");
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:339:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__listen_async.last = Dshflow_static_field_string__listen_async(a);
  final Dshflow_static_field_string__listen_async b = .last;
  sinkString(b.n);
}

Future<void> flow_static_field_string__listen_async() async {
  p('fixture.dart:348:14 flow_static_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:353:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshflow_static_field_string__awaitfor {
  final String n;
  Dshflow_static_field_string__awaitfor(this.n);
  static Dshflow_static_field_string__awaitfor last = Dshflow_static_field_string__awaitfor("");
}

Future<void> flow_static_field_string__awaitfor() async {
  p('fixture.dart:370:14 flow_static_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    Dshflow_static_field_string__awaitfor.last = Dshflow_static_field_string__awaitfor(a);
    final Dshflow_static_field_string__awaitfor b = .last;
    sinkString(b.n);
  }
}

class Dshctrl_2__await {
  final String n;
  Dshctrl_2__await(this.n);
  static Dshctrl_2__await last = Dshctrl_2__await("");
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:389:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__await.last = Dshctrl_2__await(a);
  final Dshctrl_2__await b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:398:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Dshctrl_2__then {
  final String n;
  Dshctrl_2__then(this.n);
  static Dshctrl_2__then last = Dshctrl_2__then("");
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:410:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__then.last = Dshctrl_2__then(a);
  final Dshctrl_2__then b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:419:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Dshctrl_2__listen {
  final String n;
  Dshctrl_2__listen(this.n);
  static Dshctrl_2__listen last = Dshctrl_2__listen("");
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:432:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__listen.last = Dshctrl_2__listen(a);
  final Dshctrl_2__listen b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:441:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:446:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dshctrl_2__listen_async {
  final String n;
  Dshctrl_2__listen_async(this.n);
  static Dshctrl_2__listen_async last = Dshctrl_2__listen_async("");
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:463:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__listen_async.last = Dshctrl_2__listen_async(a);
  final Dshctrl_2__listen_async b = .last;
  sinkString(b.n);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:472:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:477:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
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
  static Dshctrl_2__awaitfor last = Dshctrl_2__awaitfor("");
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:494:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    Dshctrl_2__awaitfor.last = Dshctrl_2__awaitfor(a);
    final Dshctrl_2__awaitfor b = .last;
    sinkString(b.n);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__await': flow_static_field__await, 'flow_static_field__then': flow_static_field__then, 'flow_static_field__listen': flow_static_field__listen, 'flow_static_field__listen_async': flow_static_field__listen_async, 'flow_static_field__awaitfor': flow_static_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_static_field_string__await': flow_static_field_string__await, 'flow_static_field_string__then': flow_static_field_string__then, 'flow_static_field_string__listen': flow_static_field_string__listen, 'flow_static_field_string__listen_async': flow_static_field_string__listen_async, 'flow_static_field_string__awaitfor': flow_static_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
