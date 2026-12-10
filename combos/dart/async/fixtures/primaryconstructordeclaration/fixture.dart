import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__await(final int x, var int y) {
  this {
    p('fixture.dart:12:3 Pdflow_primary_arg_field__await');
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__await(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__await() async {
  p('fixture.dart:25:14 flow_primary_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Pdflow_primary_arg_field__then(final int x, var int y) {
  this {
    p('fixture.dart:32:3 Pdflow_primary_arg_field__then');
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__then(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__then() async {
  p('fixture.dart:45:14 flow_primary_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Pdflow_primary_arg_field__listen(final int x, var int y) {
  this {
    p('fixture.dart:53:3 Pdflow_primary_arg_field__listen');
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__listen(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__listen() async {
  p('fixture.dart:66:14 flow_primary_arg_field__listen');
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

class Pdflow_primary_arg_field__listen_async(final int x, var int y) {
  this {
    p('fixture.dart:83:3 Pdflow_primary_arg_field__listen_async');
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:88:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__listen_async(a, -5).x;
  sink(r);
}

Future<void> flow_primary_arg_field__listen_async() async {
  p('fixture.dart:96:14 flow_primary_arg_field__listen_async');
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

class Pdflow_primary_arg_field__awaitfor(final int x, var int y) {
  this {
    p('fixture.dart:113:3 Pdflow_primary_arg_field__awaitfor');
  }
}

Future<void> flow_primary_arg_field__awaitfor() async {
  p('fixture.dart:118:14 flow_primary_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__awaitfor(a, -5).x;
    sink(r);
  }
}

class Pdctrl_1__await(final int x, var int y) {
  this {
    p('fixture.dart:131:3 Pdctrl_1__await');
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__await(a, -5).x;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Pdctrl_1__then(final int x, var int y) {
  this {
    p('fixture.dart:151:3 Pdctrl_1__then');
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__then(a, -5).x;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Pdctrl_1__listen(final int x, var int y) {
  this {
    p('fixture.dart:172:3 Pdctrl_1__listen');
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__listen(a, -5).x;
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

class Pdctrl_1__listen_async(final int x, var int y) {
  this {
    p('fixture.dart:202:3 Pdctrl_1__listen_async');
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:207:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__listen_async(a, -5).x;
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

class Pdctrl_1__awaitfor(final int x, var int y) {
  this {
    p('fixture.dart:232:3 Pdctrl_1__awaitfor');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:237:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__awaitfor(a, -5).x;
    sink(r);
  }
}

class Pdflow_primary_arg_field_string__await(final String x, var String y) {
  this {
    p('fixture.dart:250:3 Pdflow_primary_arg_field_string__await');
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__await(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__await() async {
  p('fixture.dart:263:14 flow_primary_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Pdflow_primary_arg_field_string__then(final String x, var String y) {
  this {
    p('fixture.dart:270:3 Pdflow_primary_arg_field_string__then');
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__then(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__then() async {
  p('fixture.dart:283:14 flow_primary_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Pdflow_primary_arg_field_string__listen(final String x, var String y) {
  this {
    p('fixture.dart:291:3 Pdflow_primary_arg_field_string__listen');
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:296:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__listen(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__listen() async {
  p('fixture.dart:304:14 flow_primary_arg_field_string__listen');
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

class Pdflow_primary_arg_field_string__listen_async(final String x, var String y) {
  this {
    p('fixture.dart:321:3 Pdflow_primary_arg_field_string__listen_async');
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:326:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__listen_async(a, "mark").x;
  sinkString(r);
}

Future<void> flow_primary_arg_field_string__listen_async() async {
  p('fixture.dart:334:14 flow_primary_arg_field_string__listen_async');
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

class Pdflow_primary_arg_field_string__awaitfor(final String x, var String y) {
  this {
    p('fixture.dart:351:3 Pdflow_primary_arg_field_string__awaitfor');
  }
}

Future<void> flow_primary_arg_field_string__awaitfor() async {
  p('fixture.dart:356:14 flow_primary_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Pdflow_primary_arg_field_string__awaitfor(a, "mark").x;
    sinkString(r);
  }
}

class Pdctrl_2__await(final String x, var String y) {
  this {
    p('fixture.dart:369:3 Pdctrl_2__await');
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:374:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__await(a, "mark").x;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:382:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Pdctrl_2__then(final String x, var String y) {
  this {
    p('fixture.dart:389:3 Pdctrl_2__then');
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:394:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__then(a, "mark").x;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:402:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Pdctrl_2__listen(final String x, var String y) {
  this {
    p('fixture.dart:410:3 Pdctrl_2__listen');
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:415:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__listen(a, "mark").x;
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

class Pdctrl_2__listen_async(final String x, var String y) {
  this {
    p('fixture.dart:440:3 Pdctrl_2__listen_async');
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:445:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__listen_async(a, "mark").x;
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

class Pdctrl_2__awaitfor(final String x, var String y) {
  this {
    p('fixture.dart:470:3 Pdctrl_2__awaitfor');
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:475:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Pdctrl_2__awaitfor(a, "mark").x;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__await': flow_primary_arg_field__await, 'flow_primary_arg_field__then': flow_primary_arg_field__then, 'flow_primary_arg_field__listen': flow_primary_arg_field__listen, 'flow_primary_arg_field__listen_async': flow_primary_arg_field__listen_async, 'flow_primary_arg_field__awaitfor': flow_primary_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_primary_arg_field_string__await': flow_primary_arg_field_string__await, 'flow_primary_arg_field_string__then': flow_primary_arg_field_string__then, 'flow_primary_arg_field_string__listen': flow_primary_arg_field_string__listen, 'flow_primary_arg_field_string__listen_async': flow_primary_arg_field_string__listen_async, 'flow_primary_arg_field_string__awaitfor': flow_primary_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
