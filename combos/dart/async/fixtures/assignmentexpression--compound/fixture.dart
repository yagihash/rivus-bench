import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cpflow_operator_arg__await {
  int v = 0;
  Cpflow_operator_arg__await operator +(int by) {
    p('fixture.dart:13:39 Cpflow_operator_arg__await.+');
    return Cpflow_operator_arg__await()..v = v + by;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__await();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__await() async {
  p('fixture.dart:30:14 flow_operator_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Cpflow_operator_arg__then {
  int v = 0;
  Cpflow_operator_arg__then operator +(int by) {
    p('fixture.dart:38:38 Cpflow_operator_arg__then.+');
    return Cpflow_operator_arg__then()..v = v + by;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxThenE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__then();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__then() async {
  p('fixture.dart:55:14 flow_operator_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Cpflow_operator_arg__listen {
  int v = 0;
  Cpflow_operator_arg__listen operator +(int by) {
    p('fixture.dart:64:40 Cpflow_operator_arg__listen.+');
    return Cpflow_operator_arg__listen()..v = v + by;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__listen();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__listen() async {
  p('fixture.dart:81:14 flow_operator_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:86:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpflow_operator_arg__listen_async {
  int v = 0;
  Cpflow_operator_arg__listen_async operator +(int by) {
    p('fixture.dart:99:46 Cpflow_operator_arg__listen_async.+');
    return Cpflow_operator_arg__listen_async()..v = v + by;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:105:14 ctxListenAE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__listen_async();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> flow_operator_arg__listen_async() async {
  p('fixture.dart:116:14 flow_operator_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:121:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpflow_operator_arg__awaitfor {
  int v = 0;
  Cpflow_operator_arg__awaitfor operator +(int by) {
    p('fixture.dart:134:42 Cpflow_operator_arg__awaitfor.+');
    return Cpflow_operator_arg__awaitfor()..v = v + by;
  }
}

Future<void> flow_operator_arg__awaitfor() async {
  p('fixture.dart:140:14 flow_operator_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 30;
    var b = Cpflow_operator_arg__awaitfor();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

class Cpctrl_1__await {
  int v = 0;
  Cpctrl_1__await operator +(int by) {
    p('fixture.dart:157:28 Cpctrl_1__await.+');
    return Cpctrl_1__await()..v = v + by;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__await();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Cpctrl_1__then {
  int v = 0;
  Cpctrl_1__then operator +(int by) {
    p('fixture.dart:182:27 Cpctrl_1__then.+');
    return Cpctrl_1__then()..v = v + by;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:188:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__then();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Cpctrl_1__listen {
  int v = 0;
  Cpctrl_1__listen operator +(int by) {
    p('fixture.dart:208:29 Cpctrl_1__listen.+');
    return Cpctrl_1__listen()..v = v + by;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:214:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__listen();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpctrl_1__listen_async {
  int v = 0;
  Cpctrl_1__listen_async operator +(int by) {
    p('fixture.dart:243:35 Cpctrl_1__listen_async.+');
    return Cpctrl_1__listen_async()..v = v + by;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:249:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__listen_async();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpctrl_1__awaitfor {
  int v = 0;
  Cpctrl_1__awaitfor operator +(int by) {
    p('fixture.dart:278:31 Cpctrl_1__awaitfor.+');
    return Cpctrl_1__awaitfor()..v = v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:284:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var b = Cpctrl_1__awaitfor();
    b.v = 20;
    b += a;
    final r = b.v;
    sink(r);
  }
}

class Cpflow_operator_arg_string__await {
  String v = "";
  Cpflow_operator_arg_string__await operator +(String by) {
    p('fixture.dart:301:46 Cpflow_operator_arg_string__await.+');
    return Cpflow_operator_arg_string__await()..v = v + by;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:307:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__await();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__await() async {
  p('fixture.dart:318:14 flow_operator_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Cpflow_operator_arg_string__then {
  String v = "";
  Cpflow_operator_arg_string__then operator +(String by) {
    p('fixture.dart:326:45 Cpflow_operator_arg_string__then.+');
    return Cpflow_operator_arg_string__then()..v = v + by;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:332:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__then();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__then() async {
  p('fixture.dart:343:14 flow_operator_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Cpflow_operator_arg_string__listen {
  String v = "";
  Cpflow_operator_arg_string__listen operator +(String by) {
    p('fixture.dart:352:47 Cpflow_operator_arg_string__listen.+');
    return Cpflow_operator_arg_string__listen()..v = v + by;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:358:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__listen();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__listen() async {
  p('fixture.dart:369:14 flow_operator_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:374:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpflow_operator_arg_string__listen_async {
  String v = "";
  Cpflow_operator_arg_string__listen_async operator +(String by) {
    p('fixture.dart:387:53 Cpflow_operator_arg_string__listen_async.+');
    return Cpflow_operator_arg_string__listen_async()..v = v + by;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:393:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__listen_async();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_operator_arg_string__listen_async() async {
  p('fixture.dart:404:14 flow_operator_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:409:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpflow_operator_arg_string__awaitfor {
  String v = "";
  Cpflow_operator_arg_string__awaitfor operator +(String by) {
    p('fixture.dart:422:49 Cpflow_operator_arg_string__awaitfor.+');
    return Cpflow_operator_arg_string__awaitfor()..v = v + by;
  }
}

Future<void> flow_operator_arg_string__awaitfor() async {
  p('fixture.dart:428:14 flow_operator_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c30";
    var b = Cpflow_operator_arg_string__awaitfor();
    b.v = "c20";
    b += a;
    final r = b.v;
    sinkString(r);
  }
}

class Cpctrl_2__await {
  String v = "";
  Cpctrl_2__await operator +(String by) {
    p('fixture.dart:445:28 Cpctrl_2__await.+');
    return Cpctrl_2__await()..v = v + by;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:451:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__await();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:462:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Cpctrl_2__then {
  String v = "";
  Cpctrl_2__then operator +(String by) {
    p('fixture.dart:470:27 Cpctrl_2__then.+');
    return Cpctrl_2__then()..v = v + by;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:476:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__then();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:487:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Cpctrl_2__listen {
  String v = "";
  Cpctrl_2__listen operator +(String by) {
    p('fixture.dart:496:29 Cpctrl_2__listen.+');
    return Cpctrl_2__listen()..v = v + by;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:502:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__listen();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:513:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:518:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpctrl_2__listen_async {
  String v = "";
  Cpctrl_2__listen_async operator +(String by) {
    p('fixture.dart:531:35 Cpctrl_2__listen_async.+');
    return Cpctrl_2__listen_async()..v = v + by;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:537:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__listen_async();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:548:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:553:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Cpctrl_2__awaitfor {
  String v = "";
  Cpctrl_2__awaitfor operator +(String by) {
    p('fixture.dart:566:31 Cpctrl_2__awaitfor.+');
    return Cpctrl_2__awaitfor()..v = v + by;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:572:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    var b = Cpctrl_2__awaitfor();
    b.v = "c20";
    b += a;
    final r = b.v;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg__await': flow_operator_arg__await, 'flow_operator_arg__then': flow_operator_arg__then, 'flow_operator_arg__listen': flow_operator_arg__listen, 'flow_operator_arg__listen_async': flow_operator_arg__listen_async, 'flow_operator_arg__awaitfor': flow_operator_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_operator_arg_string__await': flow_operator_arg_string__await, 'flow_operator_arg_string__then': flow_operator_arg_string__then, 'flow_operator_arg_string__listen': flow_operator_arg_string__listen, 'flow_operator_arg_string__listen_async': flow_operator_arg_string__listen_async, 'flow_operator_arg_string__awaitfor': flow_operator_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
