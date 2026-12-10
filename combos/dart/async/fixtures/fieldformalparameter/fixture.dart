import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ffflow_formal_arg_field__await {
  final int a;
  Ffflow_formal_arg_field__await(this.a);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__await(a).a;
  sink(r);
}

Future<void> flow_formal_arg_field__await() async {
  p('fixture.dart:24:14 flow_formal_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Ffflow_formal_arg_field__then {
  final int a;
  Ffflow_formal_arg_field__then(this.a);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__then(a).a;
  sink(r);
}

Future<void> flow_formal_arg_field__then() async {
  p('fixture.dart:43:14 flow_formal_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Ffflow_formal_arg_field__listen {
  final int a;
  Ffflow_formal_arg_field__listen(this.a);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__listen(a).a;
  sink(r);
}

Future<void> flow_formal_arg_field__listen() async {
  p('fixture.dart:63:14 flow_formal_arg_field__listen');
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

class Ffflow_formal_arg_field__listen_async {
  final int a;
  Ffflow_formal_arg_field__listen_async(this.a);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__listen_async(a).a;
  sink(r);
}

Future<void> flow_formal_arg_field__listen_async() async {
  p('fixture.dart:92:14 flow_formal_arg_field__listen_async');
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

class Ffflow_formal_arg_field__awaitfor {
  final int a;
  Ffflow_formal_arg_field__awaitfor(this.a);
}

Future<void> flow_formal_arg_field__awaitfor() async {
  p('fixture.dart:113:14 flow_formal_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Ffflow_formal_arg_field__awaitfor(a).a;
    sink(r);
  }
}

class Ffctrl_1__await {
  final int a;
  Ffctrl_1__await(this.a);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__await(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Ffctrl_1__then {
  final int a;
  Ffctrl_1__then(this.a);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__then(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Ffctrl_1__listen {
  final int a;
  Ffctrl_1__listen(this.a);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__listen(a).a;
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

class Ffctrl_1__listen_async {
  final int a;
  Ffctrl_1__listen_async(this.a);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__listen_async(a).a;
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

class Ffctrl_1__awaitfor {
  final int a;
  Ffctrl_1__awaitfor(this.a);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Ffctrl_1__awaitfor(a).a;
    sink(r);
  }
}

class Ffflow_formal_arg_field_string__await {
  final String a;
  Ffflow_formal_arg_field_string__await(this.a);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ffflow_formal_arg_field_string__await(a).a;
  sinkString(r);
}

Future<void> flow_formal_arg_field_string__await() async {
  p('fixture.dart:252:14 flow_formal_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Ffflow_formal_arg_field_string__then {
  final String a;
  Ffflow_formal_arg_field_string__then(this.a);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ffflow_formal_arg_field_string__then(a).a;
  sinkString(r);
}

Future<void> flow_formal_arg_field_string__then() async {
  p('fixture.dart:271:14 flow_formal_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Ffflow_formal_arg_field_string__listen {
  final String a;
  Ffflow_formal_arg_field_string__listen(this.a);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ffflow_formal_arg_field_string__listen(a).a;
  sinkString(r);
}

Future<void> flow_formal_arg_field_string__listen() async {
  p('fixture.dart:291:14 flow_formal_arg_field_string__listen');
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

class Ffflow_formal_arg_field_string__listen_async {
  final String a;
  Ffflow_formal_arg_field_string__listen_async(this.a);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ffflow_formal_arg_field_string__listen_async(a).a;
  sinkString(r);
}

Future<void> flow_formal_arg_field_string__listen_async() async {
  p('fixture.dart:320:14 flow_formal_arg_field_string__listen_async');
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

class Ffflow_formal_arg_field_string__awaitfor {
  final String a;
  Ffflow_formal_arg_field_string__awaitfor(this.a);
}

Future<void> flow_formal_arg_field_string__awaitfor() async {
  p('fixture.dart:341:14 flow_formal_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Ffflow_formal_arg_field_string__awaitfor(a).a;
    sinkString(r);
  }
}

class Ffctrl_2__await {
  final String a;
  Ffctrl_2__await(this.a);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ffctrl_2__await(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Ffctrl_2__then {
  final String a;
  Ffctrl_2__then(this.a);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ffctrl_2__then(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Ffctrl_2__listen {
  final String a;
  Ffctrl_2__listen(this.a);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:397:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ffctrl_2__listen(a).a;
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

class Ffctrl_2__listen_async {
  final String a;
  Ffctrl_2__listen_async(this.a);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ffctrl_2__listen_async(a).a;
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

class Ffctrl_2__awaitfor {
  final String a;
  Ffctrl_2__awaitfor(this.a);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:455:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Ffctrl_2__awaitfor(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_formal_arg_field__await': flow_formal_arg_field__await, 'flow_formal_arg_field__then': flow_formal_arg_field__then, 'flow_formal_arg_field__listen': flow_formal_arg_field__listen, 'flow_formal_arg_field__listen_async': flow_formal_arg_field__listen_async, 'flow_formal_arg_field__awaitfor': flow_formal_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_formal_arg_field_string__await': flow_formal_arg_field_string__await, 'flow_formal_arg_field_string__then': flow_formal_arg_field_string__then, 'flow_formal_arg_field_string__listen': flow_formal_arg_field_string__listen, 'flow_formal_arg_field_string__listen_async': flow_formal_arg_field_string__listen_async, 'flow_formal_arg_field_string__awaitfor': flow_formal_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
