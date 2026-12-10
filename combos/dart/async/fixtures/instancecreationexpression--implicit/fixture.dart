import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_implicit_arg_field__await {
  final int n;
  Bxflow_implicit_arg_field__await(this.n);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__await(a).n;
  sink(r);
}

Future<void> flow_implicit_arg_field__await() async {
  p('fixture.dart:24:14 flow_implicit_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bxflow_implicit_arg_field__then {
  final int n;
  Bxflow_implicit_arg_field__then(this.n);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__then(a).n;
  sink(r);
}

Future<void> flow_implicit_arg_field__then() async {
  p('fixture.dart:43:14 flow_implicit_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bxflow_implicit_arg_field__listen {
  final int n;
  Bxflow_implicit_arg_field__listen(this.n);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__listen(a).n;
  sink(r);
}

Future<void> flow_implicit_arg_field__listen() async {
  p('fixture.dart:63:14 flow_implicit_arg_field__listen');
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

class Bxflow_implicit_arg_field__listen_async {
  final int n;
  Bxflow_implicit_arg_field__listen_async(this.n);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__listen_async(a).n;
  sink(r);
}

Future<void> flow_implicit_arg_field__listen_async() async {
  p('fixture.dart:92:14 flow_implicit_arg_field__listen_async');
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

class Bxflow_implicit_arg_field__awaitfor {
  final int n;
  Bxflow_implicit_arg_field__awaitfor(this.n);
}

Future<void> flow_implicit_arg_field__awaitfor() async {
  p('fixture.dart:113:14 flow_implicit_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__awaitfor(a).n;
    sink(r);
  }
}

class Bxctrl_1__await {
  final int n;
  Bxctrl_1__await(this.n);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__await(a).n;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bxctrl_1__then {
  final int n;
  Bxctrl_1__then(this.n);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__then(a).n;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bxctrl_1__listen {
  final int n;
  Bxctrl_1__listen(this.n);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__listen(a).n;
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

class Bxctrl_1__listen_async {
  final int n;
  Bxctrl_1__listen_async(this.n);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__listen_async(a).n;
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

class Bxctrl_1__awaitfor {
  final int n;
  Bxctrl_1__awaitfor(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__awaitfor(a).n;
    sink(r);
  }
}

class Bxflow_implicit_arg_field_string__await {
  final String n;
  Bxflow_implicit_arg_field_string__await(this.n);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string__await(a).n;
  sinkString(r);
}

Future<void> flow_implicit_arg_field_string__await() async {
  p('fixture.dart:252:14 flow_implicit_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bxflow_implicit_arg_field_string__then {
  final String n;
  Bxflow_implicit_arg_field_string__then(this.n);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string__then(a).n;
  sinkString(r);
}

Future<void> flow_implicit_arg_field_string__then() async {
  p('fixture.dart:271:14 flow_implicit_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bxflow_implicit_arg_field_string__listen {
  final String n;
  Bxflow_implicit_arg_field_string__listen(this.n);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string__listen(a).n;
  sinkString(r);
}

Future<void> flow_implicit_arg_field_string__listen() async {
  p('fixture.dart:291:14 flow_implicit_arg_field_string__listen');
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

class Bxflow_implicit_arg_field_string__listen_async {
  final String n;
  Bxflow_implicit_arg_field_string__listen_async(this.n);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string__listen_async(a).n;
  sinkString(r);
}

Future<void> flow_implicit_arg_field_string__listen_async() async {
  p('fixture.dart:320:14 flow_implicit_arg_field_string__listen_async');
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

class Bxflow_implicit_arg_field_string__awaitfor {
  final String n;
  Bxflow_implicit_arg_field_string__awaitfor(this.n);
}

Future<void> flow_implicit_arg_field_string__awaitfor() async {
  p('fixture.dart:341:14 flow_implicit_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Bxflow_implicit_arg_field_string__awaitfor(a).n;
    sinkString(r);
  }
}

class Bxctrl_2__await {
  final String n;
  Bxctrl_2__await(this.n);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Bxctrl_2__await(a).n;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bxctrl_2__then {
  final String n;
  Bxctrl_2__then(this.n);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Bxctrl_2__then(a).n;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bxctrl_2__listen {
  final String n;
  Bxctrl_2__listen(this.n);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:397:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Bxctrl_2__listen(a).n;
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

class Bxctrl_2__listen_async {
  final String n;
  Bxctrl_2__listen_async(this.n);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Bxctrl_2__listen_async(a).n;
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

class Bxctrl_2__awaitfor {
  final String n;
  Bxctrl_2__awaitfor(this.n);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:455:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Bxctrl_2__awaitfor(a).n;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field__await': flow_implicit_arg_field__await, 'flow_implicit_arg_field__then': flow_implicit_arg_field__then, 'flow_implicit_arg_field__listen': flow_implicit_arg_field__listen, 'flow_implicit_arg_field__listen_async': flow_implicit_arg_field__listen_async, 'flow_implicit_arg_field__awaitfor': flow_implicit_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_implicit_arg_field_string__await': flow_implicit_arg_field_string__await, 'flow_implicit_arg_field_string__then': flow_implicit_arg_field_string__then, 'flow_implicit_arg_field_string__listen': flow_implicit_arg_field_string__listen, 'flow_implicit_arg_field_string__listen_async': flow_implicit_arg_field_string__listen_async, 'flow_implicit_arg_field_string__awaitfor': flow_implicit_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
