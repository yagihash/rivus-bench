import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__await {
  final int n;
  Bxflow_tearoff_arg_field__await.named(this.n);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__await.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__await() async {
  p('fixture.dart:25:14 flow_tearoff_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bxflow_tearoff_arg_field__then {
  final int n;
  Bxflow_tearoff_arg_field__then.named(this.n);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__then.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__then() async {
  p('fixture.dart:45:14 flow_tearoff_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bxflow_tearoff_arg_field__listen {
  final int n;
  Bxflow_tearoff_arg_field__listen.named(this.n);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__listen.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__listen() async {
  p('fixture.dart:66:14 flow_tearoff_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:71:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_tearoff_arg_field__listen_async {
  final int n;
  Bxflow_tearoff_arg_field__listen_async.named(this.n);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:87:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__listen_async.named;
  final r = f(a).n;
  sink(r);
}

Future<void> flow_tearoff_arg_field__listen_async() async {
  p('fixture.dart:96:14 flow_tearoff_arg_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:101:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_tearoff_arg_field__awaitfor {
  final int n;
  Bxflow_tearoff_arg_field__awaitfor.named(this.n);
}

Future<void> flow_tearoff_arg_field__awaitfor() async {
  p('fixture.dart:117:14 flow_tearoff_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__awaitfor.named;
    final r = f(a).n;
    sink(r);
  }
}

class Bxctrl_1__await {
  final int n;
  Bxctrl_1__await.named(this.n);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:135:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__await.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bxctrl_1__then {
  final int n;
  Bxctrl_1__then.named(this.n);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__then.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bxctrl_1__listen {
  final int n;
  Bxctrl_1__listen.named(this.n);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:176:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__listen.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:190:68 func-lit');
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
  Bxctrl_1__listen_async.named(this.n);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:206:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__listen_async.named;
  final r = f(a).n;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:215:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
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
  Bxctrl_1__awaitfor.named(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:236:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__awaitfor.named;
    final r = f(a).n;
    sink(r);
  }
}

class Bxflow_tearoff_arg_field_string__await {
  final String n;
  Bxflow_tearoff_arg_field_string__await.named(this.n);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:254:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__await.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__await() async {
  p('fixture.dart:263:14 flow_tearoff_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bxflow_tearoff_arg_field_string__then {
  final String n;
  Bxflow_tearoff_arg_field_string__then.named(this.n);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:274:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__then.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__then() async {
  p('fixture.dart:283:14 flow_tearoff_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bxflow_tearoff_arg_field_string__listen {
  final String n;
  Bxflow_tearoff_arg_field_string__listen.named(this.n);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:295:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__listen.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__listen() async {
  p('fixture.dart:304:14 flow_tearoff_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:309:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_tearoff_arg_field_string__listen_async {
  final String n;
  Bxflow_tearoff_arg_field_string__listen_async.named(this.n);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:325:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__listen_async.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> flow_tearoff_arg_field_string__listen_async() async {
  p('fixture.dart:334:14 flow_tearoff_arg_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:339:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bxflow_tearoff_arg_field_string__awaitfor {
  final String n;
  Bxflow_tearoff_arg_field_string__awaitfor.named(this.n);
}

Future<void> flow_tearoff_arg_field_string__awaitfor() async {
  p('fixture.dart:355:14 flow_tearoff_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final f = Bxflow_tearoff_arg_field_string__awaitfor.named;
    final r = f(a).n;
    sinkString(r);
  }
}

class Bxctrl_2__await {
  final String n;
  Bxctrl_2__await.named(this.n);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:373:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__await.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:382:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bxctrl_2__then {
  final String n;
  Bxctrl_2__then.named(this.n);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:393:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__then.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:402:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bxctrl_2__listen {
  final String n;
  Bxctrl_2__listen.named(this.n);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:414:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__listen.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:423:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:428:74 func-lit');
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
  Bxctrl_2__listen_async.named(this.n);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:444:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__listen_async.named;
  final r = f(a).n;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:453:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:458:74 func-lit');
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
  Bxctrl_2__awaitfor.named(this.n);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:474:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final f = Bxctrl_2__awaitfor.named;
    final r = f(a).n;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__await': flow_tearoff_arg_field__await, 'flow_tearoff_arg_field__then': flow_tearoff_arg_field__then, 'flow_tearoff_arg_field__listen': flow_tearoff_arg_field__listen, 'flow_tearoff_arg_field__listen_async': flow_tearoff_arg_field__listen_async, 'flow_tearoff_arg_field__awaitfor': flow_tearoff_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_tearoff_arg_field_string__await': flow_tearoff_arg_field_string__await, 'flow_tearoff_arg_field_string__then': flow_tearoff_arg_field_string__then, 'flow_tearoff_arg_field_string__listen': flow_tearoff_arg_field_string__listen, 'flow_tearoff_arg_field_string__listen_async': flow_tearoff_arg_field_string__listen_async, 'flow_tearoff_arg_field_string__awaitfor': flow_tearoff_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
