import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__await {
  final int a;

  Sbflow_super_call_arg_field__await(this.a) {
    p('fixture.dart:14:3 Sbflow_super_call_arg_field__await');
  }
}

class Sdflow_super_call_arg_field__await extends Sbflow_super_call_arg_field__await {
  Sdflow_super_call_arg_field__await(int v)
      : super(v);
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__await(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__await() async {
  p('fixture.dart:32:14 flow_super_call_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Sbflow_super_call_arg_field__then {
  final int a;

  Sbflow_super_call_arg_field__then(this.a) {
    p('fixture.dart:41:3 Sbflow_super_call_arg_field__then');
  }
}

class Sdflow_super_call_arg_field__then extends Sbflow_super_call_arg_field__then {
  Sdflow_super_call_arg_field__then(int v)
      : super(v);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__then(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__then() async {
  p('fixture.dart:59:14 flow_super_call_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Sbflow_super_call_arg_field__listen {
  final int a;

  Sbflow_super_call_arg_field__listen(this.a) {
    p('fixture.dart:69:3 Sbflow_super_call_arg_field__listen');
  }
}

class Sdflow_super_call_arg_field__listen extends Sbflow_super_call_arg_field__listen {
  Sdflow_super_call_arg_field__listen(int v)
      : super(v);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:79:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__listen(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__listen() async {
  p('fixture.dart:87:14 flow_super_call_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:92:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbflow_super_call_arg_field__listen_async {
  final int a;

  Sbflow_super_call_arg_field__listen_async(this.a) {
    p('fixture.dart:106:3 Sbflow_super_call_arg_field__listen_async');
  }
}

class Sdflow_super_call_arg_field__listen_async extends Sbflow_super_call_arg_field__listen_async {
  Sdflow_super_call_arg_field__listen_async(int v)
      : super(v);
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:116:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__listen_async(a).a;
  sink(r);
}

Future<void> flow_super_call_arg_field__listen_async() async {
  p('fixture.dart:124:14 flow_super_call_arg_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:129:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbflow_super_call_arg_field__awaitfor {
  final int a;

  Sbflow_super_call_arg_field__awaitfor(this.a) {
    p('fixture.dart:143:3 Sbflow_super_call_arg_field__awaitfor');
  }
}

class Sdflow_super_call_arg_field__awaitfor extends Sbflow_super_call_arg_field__awaitfor {
  Sdflow_super_call_arg_field__awaitfor(int v)
      : super(v);
}

Future<void> flow_super_call_arg_field__awaitfor() async {
  p('fixture.dart:153:14 flow_super_call_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__awaitfor(a).a;
    sink(r);
  }
}

class Sbctrl_1__await {
  final int a;

  Sbctrl_1__await(this.a) {
    p('fixture.dart:168:3 Sbctrl_1__await');
  }
}

class Sdctrl_1__await extends Sbctrl_1__await {
  Sdctrl_1__await(int v)
      : super(v);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:178:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__await(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Sbctrl_1__then {
  final int a;

  Sbctrl_1__then(this.a) {
    p('fixture.dart:195:3 Sbctrl_1__then');
  }
}

class Sdctrl_1__then extends Sbctrl_1__then {
  Sdctrl_1__then(int v)
      : super(v);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:205:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__then(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Sbctrl_1__listen {
  final int a;

  Sbctrl_1__listen(this.a) {
    p('fixture.dart:223:3 Sbctrl_1__listen');
  }
}

class Sdctrl_1__listen extends Sbctrl_1__listen {
  Sdctrl_1__listen(int v)
      : super(v);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:233:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__listen(a).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:241:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbctrl_1__listen_async {
  final int a;

  Sbctrl_1__listen_async(this.a) {
    p('fixture.dart:260:3 Sbctrl_1__listen_async');
  }
}

class Sdctrl_1__listen_async extends Sbctrl_1__listen_async {
  Sdctrl_1__listen_async(int v)
      : super(v);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:270:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__listen_async(a).a;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:278:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbctrl_1__awaitfor {
  final int a;

  Sbctrl_1__awaitfor(this.a) {
    p('fixture.dart:297:3 Sbctrl_1__awaitfor');
  }
}

class Sdctrl_1__awaitfor extends Sbctrl_1__awaitfor {
  Sdctrl_1__awaitfor(int v)
      : super(v);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:307:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__awaitfor(a).a;
    sink(r);
  }
}

class Sbflow_super_call_arg_field_string__await {
  final String a;

  Sbflow_super_call_arg_field_string__await(this.a) {
    p('fixture.dart:322:3 Sbflow_super_call_arg_field_string__await');
  }
}

class Sdflow_super_call_arg_field_string__await extends Sbflow_super_call_arg_field_string__await {
  Sdflow_super_call_arg_field_string__await(String v)
      : super(v);
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:332:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__await(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__await() async {
  p('fixture.dart:340:14 flow_super_call_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Sbflow_super_call_arg_field_string__then {
  final String a;

  Sbflow_super_call_arg_field_string__then(this.a) {
    p('fixture.dart:349:3 Sbflow_super_call_arg_field_string__then');
  }
}

class Sdflow_super_call_arg_field_string__then extends Sbflow_super_call_arg_field_string__then {
  Sdflow_super_call_arg_field_string__then(String v)
      : super(v);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:359:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__then(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__then() async {
  p('fixture.dart:367:14 flow_super_call_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Sbflow_super_call_arg_field_string__listen {
  final String a;

  Sbflow_super_call_arg_field_string__listen(this.a) {
    p('fixture.dart:377:3 Sbflow_super_call_arg_field_string__listen');
  }
}

class Sdflow_super_call_arg_field_string__listen extends Sbflow_super_call_arg_field_string__listen {
  Sdflow_super_call_arg_field_string__listen(String v)
      : super(v);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:387:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__listen(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__listen() async {
  p('fixture.dart:395:14 flow_super_call_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:400:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbflow_super_call_arg_field_string__listen_async {
  final String a;

  Sbflow_super_call_arg_field_string__listen_async(this.a) {
    p('fixture.dart:414:3 Sbflow_super_call_arg_field_string__listen_async');
  }
}

class Sdflow_super_call_arg_field_string__listen_async extends Sbflow_super_call_arg_field_string__listen_async {
  Sdflow_super_call_arg_field_string__listen_async(String v)
      : super(v);
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:424:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__listen_async(a).a;
  sinkString(r);
}

Future<void> flow_super_call_arg_field_string__listen_async() async {
  p('fixture.dart:432:14 flow_super_call_arg_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:437:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbflow_super_call_arg_field_string__awaitfor {
  final String a;

  Sbflow_super_call_arg_field_string__awaitfor(this.a) {
    p('fixture.dart:451:3 Sbflow_super_call_arg_field_string__awaitfor');
  }
}

class Sdflow_super_call_arg_field_string__awaitfor extends Sbflow_super_call_arg_field_string__awaitfor {
  Sdflow_super_call_arg_field_string__awaitfor(String v)
      : super(v);
}

Future<void> flow_super_call_arg_field_string__awaitfor() async {
  p('fixture.dart:461:14 flow_super_call_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Sdflow_super_call_arg_field_string__awaitfor(a).a;
    sinkString(r);
  }
}

class Sbctrl_2__await {
  final String a;

  Sbctrl_2__await(this.a) {
    p('fixture.dart:476:3 Sbctrl_2__await');
  }
}

class Sdctrl_2__await extends Sbctrl_2__await {
  Sdctrl_2__await(String v)
      : super(v);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:486:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__await(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:494:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Sbctrl_2__then {
  final String a;

  Sbctrl_2__then(this.a) {
    p('fixture.dart:503:3 Sbctrl_2__then');
  }
}

class Sdctrl_2__then extends Sbctrl_2__then {
  Sdctrl_2__then(String v)
      : super(v);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:513:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__then(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:521:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Sbctrl_2__listen {
  final String a;

  Sbctrl_2__listen(this.a) {
    p('fixture.dart:531:3 Sbctrl_2__listen');
  }
}

class Sdctrl_2__listen extends Sbctrl_2__listen {
  Sdctrl_2__listen(String v)
      : super(v);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:541:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__listen(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:549:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:554:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbctrl_2__listen_async {
  final String a;

  Sbctrl_2__listen_async(this.a) {
    p('fixture.dart:568:3 Sbctrl_2__listen_async');
  }
}

class Sdctrl_2__listen_async extends Sbctrl_2__listen_async {
  Sdctrl_2__listen_async(String v)
      : super(v);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:578:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__listen_async(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:586:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:591:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Sbctrl_2__awaitfor {
  final String a;

  Sbctrl_2__awaitfor(this.a) {
    p('fixture.dart:605:3 Sbctrl_2__awaitfor');
  }
}

class Sdctrl_2__awaitfor extends Sbctrl_2__awaitfor {
  Sdctrl_2__awaitfor(String v)
      : super(v);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:615:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Sdctrl_2__awaitfor(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__await': flow_super_call_arg_field__await, 'flow_super_call_arg_field__then': flow_super_call_arg_field__then, 'flow_super_call_arg_field__listen': flow_super_call_arg_field__listen, 'flow_super_call_arg_field__listen_async': flow_super_call_arg_field__listen_async, 'flow_super_call_arg_field__awaitfor': flow_super_call_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_super_call_arg_field_string__await': flow_super_call_arg_field_string__await, 'flow_super_call_arg_field_string__then': flow_super_call_arg_field_string__then, 'flow_super_call_arg_field_string__listen': flow_super_call_arg_field_string__listen, 'flow_super_call_arg_field_string__listen_async': flow_super_call_arg_field_string__listen_async, 'flow_super_call_arg_field_string__awaitfor': flow_super_call_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
