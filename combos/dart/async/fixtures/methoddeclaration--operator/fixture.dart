import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:13:16 Opflow_operator_receiver_field__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__await();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__await() async {
  p('fixture.dart:30:14 flow_operator_receiver_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Opflow_operator_receiver_field__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:38:16 Opflow_operator_receiver_field__then.+');
    return n + o;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__then();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__then() async {
  p('fixture.dart:55:14 flow_operator_receiver_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Opflow_operator_receiver_field__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:64:16 Opflow_operator_receiver_field__listen.+');
    return n + o;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__listen();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__listen() async {
  p('fixture.dart:81:14 flow_operator_receiver_field__listen');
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

class Opflow_operator_receiver_field__listen_async {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:99:16 Opflow_operator_receiver_field__listen_async.+');
    return n + o;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:105:14 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__listen_async();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__listen_async() async {
  p('fixture.dart:116:14 flow_operator_receiver_field__listen_async');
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

class Opflow_operator_receiver_field__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:134:16 Opflow_operator_receiver_field__awaitfor.+');
    return n + o;
  }
}

Future<void> flow_operator_receiver_field__awaitfor() async {
  p('fixture.dart:140:14 flow_operator_receiver_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__awaitfor();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class Opctrl_1__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:157:16 Opctrl_1__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__await();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Opctrl_1__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:182:16 Opctrl_1__then.+');
    return n + o;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:188:14 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__then();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Opctrl_1__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:208:16 Opctrl_1__listen.+');
    return n + o;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:214:14 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__listen();
  o.n = a;
  final r = o + b;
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

class Opctrl_1__listen_async {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:243:16 Opctrl_1__listen_async.+');
    return n + o;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:249:14 ctxListenAC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__listen_async();
  o.n = a;
  final r = o + b;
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

class Opctrl_1__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:278:16 Opctrl_1__awaitfor.+');
    return n + o;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:284:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__awaitfor();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class Opflow_operator_receiver_field_string__await {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:301:19 Opflow_operator_receiver_field_string__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:307:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__await();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__await() async {
  p('fixture.dart:318:14 flow_operator_receiver_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Opflow_operator_receiver_field_string__then {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:326:19 Opflow_operator_receiver_field_string__then.+');
    return n + o;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:332:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__then();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__then() async {
  p('fixture.dart:343:14 flow_operator_receiver_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Opflow_operator_receiver_field_string__listen {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:352:19 Opflow_operator_receiver_field_string__listen.+');
    return n + o;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:358:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__listen();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__listen() async {
  p('fixture.dart:369:14 flow_operator_receiver_field_string__listen');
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

class Opflow_operator_receiver_field_string__listen_async {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:387:19 Opflow_operator_receiver_field_string__listen_async.+');
    return n + o;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:393:14 ctxListenASE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__listen_async();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__listen_async() async {
  p('fixture.dart:404:14 flow_operator_receiver_field_string__listen_async');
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

class Opflow_operator_receiver_field_string__awaitfor {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:422:19 Opflow_operator_receiver_field_string__awaitfor.+');
    return n + o;
  }
}

Future<void> flow_operator_receiver_field_string__awaitfor() async {
  p('fixture.dart:428:14 flow_operator_receiver_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__awaitfor();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

class Opctrl_2__await {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:445:19 Opctrl_2__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:451:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__await();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:462:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Opctrl_2__then {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:470:19 Opctrl_2__then.+');
    return n + o;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:476:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__then();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:487:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Opctrl_2__listen {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:496:19 Opctrl_2__listen.+');
    return n + o;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:502:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__listen();
  o.n = a;
  final r = o + b;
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

class Opctrl_2__listen_async {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:531:19 Opctrl_2__listen_async.+');
    return n + o;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:537:14 ctxListenASC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__listen_async();
  o.n = a;
  final r = o + b;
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

class Opctrl_2__awaitfor {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:566:19 Opctrl_2__awaitfor.+');
    return n + o;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:572:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__awaitfor();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__await': flow_operator_receiver_field__await, 'flow_operator_receiver_field__then': flow_operator_receiver_field__then, 'flow_operator_receiver_field__listen': flow_operator_receiver_field__listen, 'flow_operator_receiver_field__listen_async': flow_operator_receiver_field__listen_async, 'flow_operator_receiver_field__awaitfor': flow_operator_receiver_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_operator_receiver_field_string__await': flow_operator_receiver_field_string__await, 'flow_operator_receiver_field_string__then': flow_operator_receiver_field_string__then, 'flow_operator_receiver_field_string__listen': flow_operator_receiver_field_string__listen, 'flow_operator_receiver_field_string__listen_async': flow_operator_receiver_field_string__listen_async, 'flow_operator_receiver_field_string__awaitfor': flow_operator_receiver_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
