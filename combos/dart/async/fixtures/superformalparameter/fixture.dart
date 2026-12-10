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

class Spflow_superformal_arg_field__listen_async {
  final int a;

  Spflow_superformal_arg_field__listen_async(this.a) {
    p('fixture.dart:103:3 Spflow_superformal_arg_field__listen_async');
  }
}

class Sqflow_superformal_arg_field__listen_async extends Spflow_superformal_arg_field__listen_async {
  Sqflow_superformal_arg_field__listen_async(super.a);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:112:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__listen_async(a).a;
  sink(r);
}

Future<void> flow_superformal_arg_field__listen_async() async {
  p('fixture.dart:120:14 flow_superformal_arg_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:125:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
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
    p('fixture.dart:139:3 Spflow_superformal_arg_field__awaitfor');
  }
}

class Sqflow_superformal_arg_field__awaitfor extends Spflow_superformal_arg_field__awaitfor {
  Sqflow_superformal_arg_field__awaitfor(super.a);
}

Future<void> flow_superformal_arg_field__awaitfor() async {
  p('fixture.dart:148:14 flow_superformal_arg_field__awaitfor');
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
    p('fixture.dart:163:3 Spctrl_1__await');
  }
}

class Sqctrl_1__await extends Spctrl_1__await {
  Sqctrl_1__await(super.a);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:172:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__await(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:180:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Spctrl_1__then {
  final int a;

  Spctrl_1__then(this.a) {
    p('fixture.dart:189:3 Spctrl_1__then');
  }
}

class Sqctrl_1__then extends Spctrl_1__then {
  Sqctrl_1__then(super.a);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__then(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:206:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Spctrl_1__listen {
  final int a;

  Spctrl_1__listen(this.a) {
    p('fixture.dart:216:3 Spctrl_1__listen');
  }
}

class Sqctrl_1__listen extends Spctrl_1__listen {
  Sqctrl_1__listen(super.a);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:225:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__listen(a).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:233:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spctrl_1__listen_async {
  final int a;

  Spctrl_1__listen_async(this.a) {
    p('fixture.dart:252:3 Spctrl_1__listen_async');
  }
}

class Sqctrl_1__listen_async extends Spctrl_1__listen_async {
  Sqctrl_1__listen_async(super.a);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:261:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__listen_async(a).a;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:269:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:274:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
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
    p('fixture.dart:288:3 Spctrl_1__awaitfor');
  }
}

class Sqctrl_1__awaitfor extends Spctrl_1__awaitfor {
  Sqctrl_1__awaitfor(super.a);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:297:14 ctrl_1__awaitfor');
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
    p('fixture.dart:312:3 Spflow_superformal_arg_field_string__await');
  }
}

class Sqflow_superformal_arg_field_string__await extends Spflow_superformal_arg_field_string__await {
  Sqflow_superformal_arg_field_string__await(super.a);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:321:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__await(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__await() async {
  p('fixture.dart:329:14 flow_superformal_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Spflow_superformal_arg_field_string__then {
  final String a;

  Spflow_superformal_arg_field_string__then(this.a) {
    p('fixture.dart:338:3 Spflow_superformal_arg_field_string__then');
  }
}

class Sqflow_superformal_arg_field_string__then extends Spflow_superformal_arg_field_string__then {
  Sqflow_superformal_arg_field_string__then(super.a);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:347:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__then(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__then() async {
  p('fixture.dart:355:14 flow_superformal_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Spflow_superformal_arg_field_string__listen {
  final String a;

  Spflow_superformal_arg_field_string__listen(this.a) {
    p('fixture.dart:365:3 Spflow_superformal_arg_field_string__listen');
  }
}

class Sqflow_superformal_arg_field_string__listen extends Spflow_superformal_arg_field_string__listen {
  Sqflow_superformal_arg_field_string__listen(super.a);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:374:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__listen(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__listen() async {
  p('fixture.dart:382:14 flow_superformal_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:387:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spflow_superformal_arg_field_string__listen_async {
  final String a;

  Spflow_superformal_arg_field_string__listen_async(this.a) {
    p('fixture.dart:401:3 Spflow_superformal_arg_field_string__listen_async');
  }
}

class Sqflow_superformal_arg_field_string__listen_async extends Spflow_superformal_arg_field_string__listen_async {
  Sqflow_superformal_arg_field_string__listen_async(super.a);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:410:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__listen_async(a).a;
  sinkString(r);
}

Future<void> flow_superformal_arg_field_string__listen_async() async {
  p('fixture.dart:418:14 flow_superformal_arg_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:423:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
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
    p('fixture.dart:437:3 Spflow_superformal_arg_field_string__awaitfor');
  }
}

class Sqflow_superformal_arg_field_string__awaitfor extends Spflow_superformal_arg_field_string__awaitfor {
  Sqflow_superformal_arg_field_string__awaitfor(super.a);
}

Future<void> flow_superformal_arg_field_string__awaitfor() async {
  p('fixture.dart:446:14 flow_superformal_arg_field_string__awaitfor');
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
    p('fixture.dart:461:3 Spctrl_2__await');
  }
}

class Sqctrl_2__await extends Spctrl_2__await {
  Sqctrl_2__await(super.a);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:470:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__await(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:478:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Spctrl_2__then {
  final String a;

  Spctrl_2__then(this.a) {
    p('fixture.dart:487:3 Spctrl_2__then');
  }
}

class Sqctrl_2__then extends Spctrl_2__then {
  Sqctrl_2__then(super.a);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:496:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__then(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:504:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Spctrl_2__listen {
  final String a;

  Spctrl_2__listen(this.a) {
    p('fixture.dart:514:3 Spctrl_2__listen');
  }
}

class Sqctrl_2__listen extends Spctrl_2__listen {
  Sqctrl_2__listen(super.a);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:523:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__listen(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:531:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:536:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Spctrl_2__listen_async {
  final String a;

  Spctrl_2__listen_async(this.a) {
    p('fixture.dart:550:3 Spctrl_2__listen_async');
  }
}

class Sqctrl_2__listen_async extends Spctrl_2__listen_async {
  Sqctrl_2__listen_async(super.a);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:559:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__listen_async(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:567:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:572:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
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
    p('fixture.dart:586:3 Spctrl_2__awaitfor');
  }
}

class Sqctrl_2__awaitfor extends Spctrl_2__awaitfor {
  Sqctrl_2__awaitfor(super.a);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:595:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__awaitfor(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__await': flow_superformal_arg_field__await, 'flow_superformal_arg_field__then': flow_superformal_arg_field__then, 'flow_superformal_arg_field__listen': flow_superformal_arg_field__listen, 'flow_superformal_arg_field__listen_async': flow_superformal_arg_field__listen_async, 'flow_superformal_arg_field__awaitfor': flow_superformal_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_superformal_arg_field_string__await': flow_superformal_arg_field_string__await, 'flow_superformal_arg_field_string__then': flow_superformal_arg_field_string__then, 'flow_superformal_arg_field_string__listen': flow_superformal_arg_field_string__listen, 'flow_superformal_arg_field_string__listen_async': flow_superformal_arg_field_string__listen_async, 'flow_superformal_arg_field_string__awaitfor': flow_superformal_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
