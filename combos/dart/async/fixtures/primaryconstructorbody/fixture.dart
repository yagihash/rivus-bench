import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Qbflow_body_init_field__await(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:14:3 Qbflow_body_init_field__await');
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__await(a).y;
  sink(r);
}

Future<void> flow_body_init_field__await() async {
  p('fixture.dart:27:14 flow_body_init_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Qbflow_body_init_field__then(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:36:3 Qbflow_body_init_field__then');
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__then(a).y;
  sink(r);
}

Future<void> flow_body_init_field__then() async {
  p('fixture.dart:49:14 flow_body_init_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Qbflow_body_init_field__listen(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:59:3 Qbflow_body_init_field__listen');
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__listen(a).y;
  sink(r);
}

Future<void> flow_body_init_field__listen() async {
  p('fixture.dart:72:14 flow_body_init_field__listen');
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

class Qbflow_body_init_field__awaitfor(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:91:3 Qbflow_body_init_field__awaitfor');
  }
}

Future<void> flow_body_init_field__awaitfor() async {
  p('fixture.dart:96:14 flow_body_init_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__awaitfor(a).y;
    sink(r);
  }
}

class Qbctrl_1__await(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:111:3 Qbctrl_1__await');
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:116:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__await(a).y;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:124:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Qbctrl_1__then(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:133:3 Qbctrl_1__then');
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:138:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__then(a).y;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:146:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Qbctrl_1__listen(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:156:3 Qbctrl_1__listen');
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:161:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__listen(a).y;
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

class Qbctrl_1__awaitfor(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:188:3 Qbctrl_1__awaitfor');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:193:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__awaitfor(a).y;
    sink(r);
  }
}

class Qbflow_body_init_field_string__await(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:208:3 Qbflow_body_init_field_string__await');
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:213:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__await(a).y;
  sinkString(r);
}

Future<void> flow_body_init_field_string__await() async {
  p('fixture.dart:221:14 flow_body_init_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Qbflow_body_init_field_string__then(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:230:3 Qbflow_body_init_field_string__then');
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:235:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__then(a).y;
  sinkString(r);
}

Future<void> flow_body_init_field_string__then() async {
  p('fixture.dart:243:14 flow_body_init_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Qbflow_body_init_field_string__listen(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:253:3 Qbflow_body_init_field_string__listen');
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:258:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__listen(a).y;
  sinkString(r);
}

Future<void> flow_body_init_field_string__listen() async {
  p('fixture.dart:266:14 flow_body_init_field_string__listen');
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

class Qbflow_body_init_field_string__awaitfor(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:285:3 Qbflow_body_init_field_string__awaitfor');
  }
}

Future<void> flow_body_init_field_string__awaitfor() async {
  p('fixture.dart:290:14 flow_body_init_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Qbflow_body_init_field_string__awaitfor(a).y;
    sinkString(r);
  }
}

class Qbctrl_2__await(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:305:3 Qbctrl_2__await');
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__await(a).y;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:318:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Qbctrl_2__then(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:327:3 Qbctrl_2__then');
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:332:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__then(a).y;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:340:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Qbctrl_2__listen(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:350:3 Qbctrl_2__listen');
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:355:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__listen(a).y;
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

class Qbctrl_2__awaitfor(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:382:3 Qbctrl_2__awaitfor');
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:387:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Qbctrl_2__awaitfor(a).y;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field__await': flow_body_init_field__await, 'flow_body_init_field__then': flow_body_init_field__then, 'flow_body_init_field__listen': flow_body_init_field__listen, 'flow_body_init_field__awaitfor': flow_body_init_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_body_init_field_string__await': flow_body_init_field_string__await, 'flow_body_init_field_string__then': flow_body_init_field_string__then, 'flow_body_init_field_string__listen': flow_body_init_field_string__listen, 'flow_body_init_field_string__awaitfor': flow_body_init_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
