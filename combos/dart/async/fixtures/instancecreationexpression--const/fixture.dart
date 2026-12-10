import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Csflow_const_arg__await {
  final int n;
  const Csflow_const_arg__await(this.n);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__await(-5).n + a;
  sink(r);
}

Future<void> flow_const_arg__await() async {
  p('fixture.dart:24:14 flow_const_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Csflow_const_arg__then {
  final int n;
  const Csflow_const_arg__then(this.n);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__then(-5).n + a;
  sink(r);
}

Future<void> flow_const_arg__then() async {
  p('fixture.dart:43:14 flow_const_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Csflow_const_arg__listen {
  final int n;
  const Csflow_const_arg__listen(this.n);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__listen(-5).n + a;
  sink(r);
}

Future<void> flow_const_arg__listen() async {
  p('fixture.dart:63:14 flow_const_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csflow_const_arg__listen_async {
  final int n;
  const Csflow_const_arg__listen_async(this.n);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__listen_async(-5).n + a;
  sink(r);
}

Future<void> flow_const_arg__listen_async() async {
  p('fixture.dart:92:14 flow_const_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csflow_const_arg__awaitfor {
  final int n;
  const Csflow_const_arg__awaitfor(this.n);
}

Future<void> flow_const_arg__awaitfor() async {
  p('fixture.dart:113:14 flow_const_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = const Csflow_const_arg__awaitfor(-5).n + a;
    sink(r);
  }
}

class Csctrl_1__await {
  final int n;
  const Csctrl_1__await(this.n);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__await(-5).n + a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Csctrl_1__then {
  final int n;
  const Csctrl_1__then(this.n);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__then(-5).n + a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Csctrl_1__listen {
  final int n;
  const Csctrl_1__listen(this.n);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__listen(-5).n + a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:177:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csctrl_1__listen_async {
  final int n;
  const Csctrl_1__listen_async(this.n);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__listen_async(-5).n + a;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:206:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csctrl_1__awaitfor {
  final int n;
  const Csctrl_1__awaitfor(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = const Csctrl_1__awaitfor(-5).n + a;
    sink(r);
  }
}

class Csflow_const_arg_string__await {
  final String n;
  const Csflow_const_arg_string__await(this.n);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__await("mark").n + a;
  sinkString(r);
}

Future<void> flow_const_arg_string__await() async {
  p('fixture.dart:252:14 flow_const_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Csflow_const_arg_string__then {
  final String n;
  const Csflow_const_arg_string__then(this.n);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__then("mark").n + a;
  sinkString(r);
}

Future<void> flow_const_arg_string__then() async {
  p('fixture.dart:271:14 flow_const_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Csflow_const_arg_string__listen {
  final String n;
  const Csflow_const_arg_string__listen(this.n);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__listen("mark").n + a;
  sinkString(r);
}

Future<void> flow_const_arg_string__listen() async {
  p('fixture.dart:291:14 flow_const_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:296:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csflow_const_arg_string__listen_async {
  final String n;
  const Csflow_const_arg_string__listen_async(this.n);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__listen_async("mark").n + a;
  sinkString(r);
}

Future<void> flow_const_arg_string__listen_async() async {
  p('fixture.dart:320:14 flow_const_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:325:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csflow_const_arg_string__awaitfor {
  final String n;
  const Csflow_const_arg_string__awaitfor(this.n);
}

Future<void> flow_const_arg_string__awaitfor() async {
  p('fixture.dart:341:14 flow_const_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = const Csflow_const_arg_string__awaitfor("mark").n + a;
    sinkString(r);
  }
}

class Csctrl_2__await {
  final String n;
  const Csctrl_2__await(this.n);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__await("mark").n + a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Csctrl_2__then {
  final String n;
  const Csctrl_2__then(this.n);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__then("mark").n + a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Csctrl_2__listen {
  final String n;
  const Csctrl_2__listen(this.n);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:397:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__listen("mark").n + a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:405:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:410:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csctrl_2__listen_async {
  final String n;
  const Csctrl_2__listen_async(this.n);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__listen_async("mark").n + a;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:434:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:439:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Csctrl_2__awaitfor {
  final String n;
  const Csctrl_2__awaitfor(this.n);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:455:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = const Csctrl_2__awaitfor("mark").n + a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg__await': flow_const_arg__await, 'flow_const_arg__then': flow_const_arg__then, 'flow_const_arg__listen': flow_const_arg__listen, 'flow_const_arg__listen_async': flow_const_arg__listen_async, 'flow_const_arg__awaitfor': flow_const_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_const_arg_string__await': flow_const_arg_string__await, 'flow_const_arg_string__then': flow_const_arg_string__then, 'flow_const_arg_string__listen': flow_const_arg_string__listen, 'flow_const_arg_string__listen_async': flow_const_arg_string__listen_async, 'flow_const_arg_string__awaitfor': flow_const_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
