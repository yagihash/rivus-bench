import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__await {
  final int a;

  Spflow_superformal_arg_field__await(this.a) {
    p('fixture.dart:14:3 Spflow_superformal_arg_field__await');
  }
}

class Sqflow_superformal_arg_field__await extends Spflow_superformal_arg_field__await {
  Sqflow_superformal_arg_field__await(super.a);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__await(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__await() async {
  p('fixture.dart:31:14 flow_superformal_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Spflow_superformal_arg_field__then {
  final int a;

  Spflow_superformal_arg_field__then(this.a) {
    p('fixture.dart:40:3 Spflow_superformal_arg_field__then');
  }
}

class Sqflow_superformal_arg_field__then extends Spflow_superformal_arg_field__then {
  Sqflow_superformal_arg_field__then(super.a);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:49:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__then(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__then() async {
  p('fixture.dart:57:14 flow_superformal_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Spflow_superformal_arg_field__listen {
  final int a;

  Spflow_superformal_arg_field__listen(this.a) {
    p('fixture.dart:67:3 Spflow_superformal_arg_field__listen');
  }
}

class Sqflow_superformal_arg_field__listen extends Spflow_superformal_arg_field__listen {
  Sqflow_superformal_arg_field__listen(super.a);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:76:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__listen(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__listen() async {
  p('fixture.dart:84:14 flow_superformal_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:89:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spflow_superformal_arg_field__awaitfor {
  final int a;

  Spflow_superformal_arg_field__awaitfor(this.a) {
    p('fixture.dart:103:3 Spflow_superformal_arg_field__awaitfor');
  }
}

class Sqflow_superformal_arg_field__awaitfor extends Spflow_superformal_arg_field__awaitfor {
  Sqflow_superformal_arg_field__awaitfor(super.a);
}

Future<void> flow_superformal_arg_field__awaitfor() async {
  p('fixture.dart:112:14 flow_superformal_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__awaitfor(a).a;
    sink(r);
  }
}

class Spctrl_1__await {
  final int a;

  Spctrl_1__await(this.a) {
    p('fixture.dart:127:3 Spctrl_1__await');
  }
}

class Sqctrl_1__await extends Spctrl_1__await {
  Sqctrl_1__await(super.a);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__await(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Spctrl_1__then {
  final int a;

  Spctrl_1__then(this.a) {
    p('fixture.dart:153:3 Spctrl_1__then');
  }
}

class Sqctrl_1__then extends Spctrl_1__then {
  Sqctrl_1__then(super.a);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:162:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__then(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Spctrl_1__listen {
  final int a;

  Spctrl_1__listen(this.a) {
    p('fixture.dart:180:3 Spctrl_1__listen');
  }
}

class Sqctrl_1__listen extends Spctrl_1__listen {
  Sqctrl_1__listen(super.a);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__listen(a).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:197:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spctrl_1__awaitfor {
  final int a;

  Spctrl_1__awaitfor(this.a) {
    p('fixture.dart:216:3 Spctrl_1__awaitfor');
  }
}

class Sqctrl_1__awaitfor extends Spctrl_1__awaitfor {
  Sqctrl_1__awaitfor(super.a);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:225:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__awaitfor(a).a;
    sink(r);
  }
}

class Spflow_superformal_arg_field_string__await {
  final String a;

  Spflow_superformal_arg_field_string__await(this.a) {
    p('fixture.dart:240:3 Spflow_superformal_arg_field_string__await');
  }
}

class Sqflow_superformal_arg_field_string__await extends Spflow_superformal_arg_field_string__await {
  Sqflow_superformal_arg_field_string__await(super.a);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:249:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__await(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__await() async {
  p('fixture.dart:257:14 flow_superformal_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Spflow_superformal_arg_field_string__then {
  final String a;

  Spflow_superformal_arg_field_string__then(this.a) {
    p('fixture.dart:266:3 Spflow_superformal_arg_field_string__then');
  }
}

class Sqflow_superformal_arg_field_string__then extends Spflow_superformal_arg_field_string__then {
  Sqflow_superformal_arg_field_string__then(super.a);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__then(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__then() async {
  p('fixture.dart:283:14 flow_superformal_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Spflow_superformal_arg_field_string__listen {
  final String a;

  Spflow_superformal_arg_field_string__listen(this.a) {
    p('fixture.dart:293:3 Spflow_superformal_arg_field_string__listen');
  }
}

class Sqflow_superformal_arg_field_string__listen extends Spflow_superformal_arg_field_string__listen {
  Sqflow_superformal_arg_field_string__listen(super.a);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:302:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__listen(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__listen() async {
  p('fixture.dart:310:14 flow_superformal_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:315:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spflow_superformal_arg_field_string__awaitfor {
  final String a;

  Spflow_superformal_arg_field_string__awaitfor(this.a) {
    p('fixture.dart:329:3 Spflow_superformal_arg_field_string__awaitfor');
  }
}

class Sqflow_superformal_arg_field_string__awaitfor extends Spflow_superformal_arg_field_string__awaitfor {
  Sqflow_superformal_arg_field_string__awaitfor(super.a);
}

Future<void> flow_superformal_arg_field_string__awaitfor() async {
  p('fixture.dart:338:14 flow_superformal_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Sqflow_superformal_arg_field_string__awaitfor(a).a;
    sinkString(r);
  }
}

class Spctrl_2__await {
  final String a;

  Spctrl_2__await(this.a) {
    p('fixture.dart:353:3 Spctrl_2__await');
  }
}

class Sqctrl_2__await extends Spctrl_2__await {
  Sqctrl_2__await(super.a);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:362:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__await(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:370:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Spctrl_2__then {
  final String a;

  Spctrl_2__then(this.a) {
    p('fixture.dart:379:3 Spctrl_2__then');
  }
}

class Sqctrl_2__then extends Spctrl_2__then {
  Sqctrl_2__then(super.a);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:388:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__then(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:396:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Spctrl_2__listen {
  final String a;

  Spctrl_2__listen(this.a) {
    p('fixture.dart:406:3 Spctrl_2__listen');
  }
}

class Sqctrl_2__listen extends Spctrl_2__listen {
  Sqctrl_2__listen(super.a);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:415:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__listen(a).a;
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

class Spctrl_2__awaitfor {
  final String a;

  Spctrl_2__awaitfor(this.a) {
    p('fixture.dart:442:3 Spctrl_2__awaitfor');
  }
}

class Sqctrl_2__awaitfor extends Spctrl_2__awaitfor {
  Sqctrl_2__awaitfor(super.a);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:451:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__awaitfor(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__await': flow_superformal_arg_field__await, 'flow_superformal_arg_field__then': flow_superformal_arg_field__then, 'flow_superformal_arg_field__listen': flow_superformal_arg_field__listen, 'flow_superformal_arg_field__awaitfor': flow_superformal_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_superformal_arg_field_string__await': flow_superformal_arg_field_string__await, 'flow_superformal_arg_field_string__then': flow_superformal_arg_field_string__then, 'flow_superformal_arg_field_string__listen': flow_superformal_arg_field_string__listen, 'flow_superformal_arg_field_string__awaitfor': flow_superformal_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
