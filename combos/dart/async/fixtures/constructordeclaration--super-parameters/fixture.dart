import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field__await {
  final int a;
  final int b;
  Baseflow_super_arg_field__await(this.a, this.b);
}

class Derivedflow_super_arg_field__await extends Baseflow_super_arg_field__await {
  Derivedflow_super_arg_field__await(super.a, super.b);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__await(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__await() async {
  p('fixture.dart:29:14 flow_super_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Baseflow_super_arg_field__then {
  final int a;
  final int b;
  Baseflow_super_arg_field__then(this.a, this.b);
}

class Derivedflow_super_arg_field__then extends Baseflow_super_arg_field__then {
  Derivedflow_super_arg_field__then(super.a, super.b);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__then(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__then() async {
  p('fixture.dart:53:14 flow_super_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Baseflow_super_arg_field__listen {
  final int a;
  final int b;
  Baseflow_super_arg_field__listen(this.a, this.b);
}

class Derivedflow_super_arg_field__listen extends Baseflow_super_arg_field__listen {
  Derivedflow_super_arg_field__listen(super.a, super.b);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__listen(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__listen() async {
  p('fixture.dart:78:14 flow_super_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Baseflow_super_arg_field__listen_async {
  final int a;
  final int b;
  Baseflow_super_arg_field__listen_async(this.a, this.b);
}

class Derivedflow_super_arg_field__listen_async extends Baseflow_super_arg_field__listen_async {
  Derivedflow_super_arg_field__listen_async(super.a, super.b);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:104:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__listen_async(a, 0).a;
  sink(r);
}

Future<void> flow_super_arg_field__listen_async() async {
  p('fixture.dart:112:14 flow_super_arg_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:117:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Baseflow_super_arg_field__awaitfor {
  final int a;
  final int b;
  Baseflow_super_arg_field__awaitfor(this.a, this.b);
}

class Derivedflow_super_arg_field__awaitfor extends Baseflow_super_arg_field__awaitfor {
  Derivedflow_super_arg_field__awaitfor(super.a, super.b);
}

Future<void> flow_super_arg_field__awaitfor() async {
  p('fixture.dart:138:14 flow_super_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__awaitfor(a, 0).a;
    sink(r);
  }
}

class Basectrl_1__await {
  final int a;
  final int b;
  Basectrl_1__await(this.a, this.b);
}

class Derivedctrl_1__await extends Basectrl_1__await {
  Derivedctrl_1__await(super.a, super.b);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:160:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__await(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Basectrl_1__then {
  final int a;
  final int b;
  Basectrl_1__then(this.a, this.b);
}

class Derivedctrl_1__then extends Basectrl_1__then {
  Derivedctrl_1__then(super.a, super.b);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:184:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__then(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Basectrl_1__listen {
  final int a;
  final int b;
  Basectrl_1__listen(this.a, this.b);
}

class Derivedctrl_1__listen extends Basectrl_1__listen {
  Derivedctrl_1__listen(super.a, super.b);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__listen(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:217:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Basectrl_1__listen_async {
  final int a;
  final int b;
  Basectrl_1__listen_async(this.a, this.b);
}

class Derivedctrl_1__listen_async extends Basectrl_1__listen_async {
  Derivedctrl_1__listen_async(super.a, super.b);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:243:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__listen_async(a, 0).a;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:251:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Basectrl_1__awaitfor {
  final int a;
  final int b;
  Basectrl_1__awaitfor(this.a, this.b);
}

class Derivedctrl_1__awaitfor extends Basectrl_1__awaitfor {
  Derivedctrl_1__awaitfor(super.a, super.b);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:277:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__awaitfor(a, 0).a;
    sink(r);
  }
}

class Baseflow_super_arg_field_string__await {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__await(this.a, this.b);
}

class Derivedflow_super_arg_field_string__await extends Baseflow_super_arg_field_string__await {
  Derivedflow_super_arg_field_string__await(super.a, super.b);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__await(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__await() async {
  p('fixture.dart:307:14 flow_super_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Baseflow_super_arg_field_string__then {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__then(this.a, this.b);
}

class Derivedflow_super_arg_field_string__then extends Baseflow_super_arg_field_string__then {
  Derivedflow_super_arg_field_string__then(super.a, super.b);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:323:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__then(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__then() async {
  p('fixture.dart:331:14 flow_super_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Baseflow_super_arg_field_string__listen {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__listen(this.a, this.b);
}

class Derivedflow_super_arg_field_string__listen extends Baseflow_super_arg_field_string__listen {
  Derivedflow_super_arg_field_string__listen(super.a, super.b);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:348:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__listen(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__listen() async {
  p('fixture.dart:356:14 flow_super_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:361:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Baseflow_super_arg_field_string__listen_async {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__listen_async(this.a, this.b);
}

class Derivedflow_super_arg_field_string__listen_async extends Baseflow_super_arg_field_string__listen_async {
  Derivedflow_super_arg_field_string__listen_async(super.a, super.b);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__listen_async(a, "").a;
  sinkString(r);
}

Future<void> flow_super_arg_field_string__listen_async() async {
  p('fixture.dart:390:14 flow_super_arg_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:395:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Baseflow_super_arg_field_string__awaitfor {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__awaitfor(this.a, this.b);
}

class Derivedflow_super_arg_field_string__awaitfor extends Baseflow_super_arg_field_string__awaitfor {
  Derivedflow_super_arg_field_string__awaitfor(super.a, super.b);
}

Future<void> flow_super_arg_field_string__awaitfor() async {
  p('fixture.dart:416:14 flow_super_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Derivedflow_super_arg_field_string__awaitfor(a, "").a;
    sinkString(r);
  }
}

class Basectrl_2__await {
  final String a;
  final String b;
  Basectrl_2__await(this.a, this.b);
}

class Derivedctrl_2__await extends Basectrl_2__await {
  Derivedctrl_2__await(super.a, super.b);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:438:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__await(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:446:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Basectrl_2__then {
  final String a;
  final String b;
  Basectrl_2__then(this.a, this.b);
}

class Derivedctrl_2__then extends Basectrl_2__then {
  Derivedctrl_2__then(super.a, super.b);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:462:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__then(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:470:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Basectrl_2__listen {
  final String a;
  final String b;
  Basectrl_2__listen(this.a, this.b);
}

class Derivedctrl_2__listen extends Basectrl_2__listen {
  Derivedctrl_2__listen(super.a, super.b);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:487:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__listen(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:495:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:500:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Basectrl_2__listen_async {
  final String a;
  final String b;
  Basectrl_2__listen_async(this.a, this.b);
}

class Derivedctrl_2__listen_async extends Basectrl_2__listen_async {
  Derivedctrl_2__listen_async(super.a, super.b);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:521:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__listen_async(a, "").a;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:529:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:534:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Basectrl_2__awaitfor {
  final String a;
  final String b;
  Basectrl_2__awaitfor(this.a, this.b);
}

class Derivedctrl_2__awaitfor extends Basectrl_2__awaitfor {
  Derivedctrl_2__awaitfor(super.a, super.b);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:555:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Derivedctrl_2__awaitfor(a, "").a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__await': flow_super_arg_field__await, 'flow_super_arg_field__then': flow_super_arg_field__then, 'flow_super_arg_field__listen': flow_super_arg_field__listen, 'flow_super_arg_field__listen_async': flow_super_arg_field__listen_async, 'flow_super_arg_field__awaitfor': flow_super_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_super_arg_field_string__await': flow_super_arg_field_string__await, 'flow_super_arg_field_string__then': flow_super_arg_field_string__then, 'flow_super_arg_field_string__listen': flow_super_arg_field_string__listen, 'flow_super_arg_field_string__listen_async': flow_super_arg_field_string__listen_async, 'flow_super_arg_field_string__awaitfor': flow_super_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
