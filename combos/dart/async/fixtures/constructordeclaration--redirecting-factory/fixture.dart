import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field__await {
  final int n;

  factory Dotflow_redirect_arg_field__await(int n) = Dotflow_redirect_arg_field__await._;

  Dotflow_redirect_arg_field__await._(this.n);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__await(a).n;
  sink(r);
}

Future<void> flow_redirect_arg_field__await() async {
  p('fixture.dart:27:14 flow_redirect_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Dotflow_redirect_arg_field__then {
  final int n;

  factory Dotflow_redirect_arg_field__then(int n) = Dotflow_redirect_arg_field__then._;

  Dotflow_redirect_arg_field__then._(this.n);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__then(a).n;
  sink(r);
}

Future<void> flow_redirect_arg_field__then() async {
  p('fixture.dart:49:14 flow_redirect_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Dotflow_redirect_arg_field__listen {
  final int n;

  factory Dotflow_redirect_arg_field__listen(int n) = Dotflow_redirect_arg_field__listen._;

  Dotflow_redirect_arg_field__listen._(this.n);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__listen(a).n;
  sink(r);
}

Future<void> flow_redirect_arg_field__listen() async {
  p('fixture.dart:72:14 flow_redirect_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dotflow_redirect_arg_field__awaitfor {
  final int n;

  factory Dotflow_redirect_arg_field__awaitfor(int n) = Dotflow_redirect_arg_field__awaitfor._;

  Dotflow_redirect_arg_field__awaitfor._(this.n);
}

Future<void> flow_redirect_arg_field__awaitfor() async {
  p('fixture.dart:96:14 flow_redirect_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__awaitfor(a).n;
    sink(r);
  }
}

class Dotctrl_1__await {
  final int n;

  factory Dotctrl_1__await(int n) = Dotctrl_1__await._;

  Dotctrl_1__await._(this.n);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:116:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__await(a).n;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:124:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Dotctrl_1__then {
  final int n;

  factory Dotctrl_1__then(int n) = Dotctrl_1__then._;

  Dotctrl_1__then._(this.n);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:138:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__then(a).n;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:146:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Dotctrl_1__listen {
  final int n;

  factory Dotctrl_1__listen(int n) = Dotctrl_1__listen._;

  Dotctrl_1__listen._(this.n);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:161:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__listen(a).n;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:169:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dotctrl_1__awaitfor {
  final int n;

  factory Dotctrl_1__awaitfor(int n) = Dotctrl_1__awaitfor._;

  Dotctrl_1__awaitfor._(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:193:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__awaitfor(a).n;
    sink(r);
  }
}

class Dotflow_redirect_arg_field_string__await {
  final String n;

  factory Dotflow_redirect_arg_field_string__await(String n) = Dotflow_redirect_arg_field_string__await._;

  Dotflow_redirect_arg_field_string__await._(this.n);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:213:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__await(a).n;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__await() async {
  p('fixture.dart:221:14 flow_redirect_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Dotflow_redirect_arg_field_string__then {
  final String n;

  factory Dotflow_redirect_arg_field_string__then(String n) = Dotflow_redirect_arg_field_string__then._;

  Dotflow_redirect_arg_field_string__then._(this.n);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:235:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__then(a).n;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__then() async {
  p('fixture.dart:243:14 flow_redirect_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Dotflow_redirect_arg_field_string__listen {
  final String n;

  factory Dotflow_redirect_arg_field_string__listen(String n) = Dotflow_redirect_arg_field_string__listen._;

  Dotflow_redirect_arg_field_string__listen._(this.n);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:258:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__listen(a).n;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__listen() async {
  p('fixture.dart:266:14 flow_redirect_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:271:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dotflow_redirect_arg_field_string__awaitfor {
  final String n;

  factory Dotflow_redirect_arg_field_string__awaitfor(String n) = Dotflow_redirect_arg_field_string__awaitfor._;

  Dotflow_redirect_arg_field_string__awaitfor._(this.n);
}

Future<void> flow_redirect_arg_field_string__awaitfor() async {
  p('fixture.dart:290:14 flow_redirect_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Dotflow_redirect_arg_field_string__awaitfor(a).n;
    sinkString(r);
  }
}

class Dotctrl_2__await {
  final String n;

  factory Dotctrl_2__await(String n) = Dotctrl_2__await._;

  Dotctrl_2__await._(this.n);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__await(a).n;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:318:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Dotctrl_2__then {
  final String n;

  factory Dotctrl_2__then(String n) = Dotctrl_2__then._;

  Dotctrl_2__then._(this.n);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:332:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__then(a).n;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:340:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Dotctrl_2__listen {
  final String n;

  factory Dotctrl_2__listen(String n) = Dotctrl_2__listen._;

  Dotctrl_2__listen._(this.n);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:355:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__listen(a).n;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:363:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:368:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Dotctrl_2__awaitfor {
  final String n;

  factory Dotctrl_2__awaitfor(String n) = Dotctrl_2__awaitfor._;

  Dotctrl_2__awaitfor._(this.n);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:387:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Dotctrl_2__awaitfor(a).n;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__await': flow_redirect_arg_field__await, 'flow_redirect_arg_field__then': flow_redirect_arg_field__then, 'flow_redirect_arg_field__listen': flow_redirect_arg_field__listen, 'flow_redirect_arg_field__awaitfor': flow_redirect_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_redirect_arg_field_string__await': flow_redirect_arg_field_string__await, 'flow_redirect_arg_field_string__then': flow_redirect_arg_field_string__then, 'flow_redirect_arg_field_string__listen': flow_redirect_arg_field_string__listen, 'flow_redirect_arg_field_string__awaitfor': flow_redirect_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
