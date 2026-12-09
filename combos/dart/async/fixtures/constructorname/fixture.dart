import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_named_arg_field__await<T> {
  final T a;
  Pairflow_named_arg_field__await.of(this.a);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__await<int>.of(a).a;
  sink(r);
}

Future<void> flow_named_arg_field__await() async {
  p('fixture.dart:24:14 flow_named_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Pairflow_named_arg_field__then<T> {
  final T a;
  Pairflow_named_arg_field__then.of(this.a);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__then<int>.of(a).a;
  sink(r);
}

Future<void> flow_named_arg_field__then() async {
  p('fixture.dart:43:14 flow_named_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Pairflow_named_arg_field__listen<T> {
  final T a;
  Pairflow_named_arg_field__listen.of(this.a);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__listen<int>.of(a).a;
  sink(r);
}

Future<void> flow_named_arg_field__listen() async {
  p('fixture.dart:63:14 flow_named_arg_field__listen');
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

class Pairflow_named_arg_field__awaitfor<T> {
  final T a;
  Pairflow_named_arg_field__awaitfor.of(this.a);
}

Future<void> flow_named_arg_field__awaitfor() async {
  p('fixture.dart:84:14 flow_named_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__awaitfor<int>.of(a).a;
    sink(r);
  }
}

class Pairctrl_1__await<T> {
  final T a;
  Pairctrl_1__await.of(this.a);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__await<int>.of(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Pairctrl_1__then<T> {
  final T a;
  Pairctrl_1__then.of(this.a);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__then<int>.of(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:128:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Pairctrl_1__listen<T> {
  final T a;
  Pairctrl_1__listen.of(this.a);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:140:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__listen<int>.of(a).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:148:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:153:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_1__awaitfor<T> {
  final T a;
  Pairctrl_1__awaitfor.of(this.a);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:169:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__awaitfor<int>.of(a).a;
    sink(r);
  }
}

class Pairflow_named_arg_field_string__await<T> {
  final T a;
  Pairflow_named_arg_field_string__await.of(this.a);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:186:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__await<String>.of(a).a;
  sinkString(r);
}

Future<void> flow_named_arg_field_string__await() async {
  p('fixture.dart:194:14 flow_named_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Pairflow_named_arg_field_string__then<T> {
  final T a;
  Pairflow_named_arg_field_string__then.of(this.a);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__then<String>.of(a).a;
  sinkString(r);
}

Future<void> flow_named_arg_field_string__then() async {
  p('fixture.dart:213:14 flow_named_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Pairflow_named_arg_field_string__listen<T> {
  final T a;
  Pairflow_named_arg_field_string__listen.of(this.a);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__listen<String>.of(a).a;
  sinkString(r);
}

Future<void> flow_named_arg_field_string__listen() async {
  p('fixture.dart:233:14 flow_named_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:238:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairflow_named_arg_field_string__awaitfor<T> {
  final T a;
  Pairflow_named_arg_field_string__awaitfor.of(this.a);
}

Future<void> flow_named_arg_field_string__awaitfor() async {
  p('fixture.dart:254:14 flow_named_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = new Pairflow_named_arg_field_string__awaitfor<String>.of(a).a;
    sinkString(r);
  }
}

class Pairctrl_2__await<T> {
  final T a;
  Pairctrl_2__await.of(this.a);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:271:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__await<String>.of(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:279:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Pairctrl_2__then<T> {
  final T a;
  Pairctrl_2__then.of(this.a);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__then<String>.of(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:298:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Pairctrl_2__listen<T> {
  final T a;
  Pairctrl_2__listen.of(this.a);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__listen<String>.of(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:318:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:323:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_2__awaitfor<T> {
  final T a;
  Pairctrl_2__awaitfor.of(this.a);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:339:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = new Pairctrl_2__awaitfor<String>.of(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field__await': flow_named_arg_field__await, 'flow_named_arg_field__then': flow_named_arg_field__then, 'flow_named_arg_field__listen': flow_named_arg_field__listen, 'flow_named_arg_field__awaitfor': flow_named_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_named_arg_field_string__await': flow_named_arg_field_string__await, 'flow_named_arg_field_string__then': flow_named_arg_field_string__then, 'flow_named_arg_field_string__listen': flow_named_arg_field_string__listen, 'flow_named_arg_field_string__awaitfor': flow_named_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
