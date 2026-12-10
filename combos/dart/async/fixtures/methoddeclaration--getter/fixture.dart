import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__await {
  int s = 0;
  int get g {
    p('fixture.dart:13:11 Gtflow_getter_field_result__await.g');
    return s;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__await();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__await() async {
  p('fixture.dart:29:14 flow_getter_field_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Gtflow_getter_field_result__then {
  int s = 0;
  int get g {
    p('fixture.dart:37:11 Gtflow_getter_field_result__then.g');
    return s;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__then();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__then() async {
  p('fixture.dart:53:14 flow_getter_field_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Gtflow_getter_field_result__listen {
  int s = 0;
  int get g {
    p('fixture.dart:62:11 Gtflow_getter_field_result__listen.g');
    return s;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__listen();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__listen() async {
  p('fixture.dart:78:14 flow_getter_field_result__listen');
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

class Gtflow_getter_field_result__listen_async {
  int s = 0;
  int get g {
    p('fixture.dart:96:11 Gtflow_getter_field_result__listen_async.g');
    return s;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:102:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__listen_async();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__listen_async() async {
  p('fixture.dart:112:14 flow_getter_field_result__listen_async');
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

class Gtflow_getter_field_result__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:130:11 Gtflow_getter_field_result__awaitfor.g');
    return s;
  }
}

Future<void> flow_getter_field_result__awaitfor() async {
  p('fixture.dart:136:14 flow_getter_field_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__awaitfor();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

class Gtctrl_1__await {
  int s = 0;
  int get g {
    p('fixture.dart:152:11 Gtctrl_1__await.g');
    return s;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:158:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__await();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Gtctrl_1__then {
  int s = 0;
  int get g {
    p('fixture.dart:176:11 Gtctrl_1__then.g');
    return s;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:182:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__then();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Gtctrl_1__listen {
  int s = 0;
  int get g {
    p('fixture.dart:201:11 Gtctrl_1__listen.g');
    return s;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:207:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__listen();
  o.s = a;
  final r = o.g;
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

class Gtctrl_1__listen_async {
  int s = 0;
  int get g {
    p('fixture.dart:235:11 Gtctrl_1__listen_async.g');
    return s;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:241:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__listen_async();
  o.s = a;
  final r = o.g;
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

class Gtctrl_1__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:269:11 Gtctrl_1__awaitfor.g');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:275:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__awaitfor();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

class Gtflow_getter_field_result_string__await {
  String s = "";
  String get g {
    p('fixture.dart:291:14 Gtflow_getter_field_result_string__await.g');
    return s;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:297:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__await();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__await() async {
  p('fixture.dart:307:14 flow_getter_field_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Gtflow_getter_field_result_string__then {
  String s = "";
  String get g {
    p('fixture.dart:315:14 Gtflow_getter_field_result_string__then.g');
    return s;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:321:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__then();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__then() async {
  p('fixture.dart:331:14 flow_getter_field_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Gtflow_getter_field_result_string__listen {
  String s = "";
  String get g {
    p('fixture.dart:340:14 Gtflow_getter_field_result_string__listen.g');
    return s;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:346:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__listen();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__listen() async {
  p('fixture.dart:356:14 flow_getter_field_result_string__listen');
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

class Gtflow_getter_field_result_string__listen_async {
  String s = "";
  String get g {
    p('fixture.dart:374:14 Gtflow_getter_field_result_string__listen_async.g');
    return s;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:380:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__listen_async();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__listen_async() async {
  p('fixture.dart:390:14 flow_getter_field_result_string__listen_async');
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

class Gtflow_getter_field_result_string__awaitfor {
  String s = "";
  String get g {
    p('fixture.dart:408:14 Gtflow_getter_field_result_string__awaitfor.g');
    return s;
  }
}

Future<void> flow_getter_field_result_string__awaitfor() async {
  p('fixture.dart:414:14 flow_getter_field_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Gtflow_getter_field_result_string__awaitfor();
    o.s = a;
    final r = o.g;
    sinkString(r);
  }
}

class Gtctrl_2__await {
  String s = "";
  String get g {
    p('fixture.dart:430:14 Gtctrl_2__await.g');
    return s;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:436:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__await();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:446:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Gtctrl_2__then {
  String s = "";
  String get g {
    p('fixture.dart:454:14 Gtctrl_2__then.g');
    return s;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:460:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__then();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:470:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Gtctrl_2__listen {
  String s = "";
  String get g {
    p('fixture.dart:479:14 Gtctrl_2__listen.g');
    return s;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:485:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__listen();
  o.s = a;
  final r = o.g;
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

class Gtctrl_2__listen_async {
  String s = "";
  String get g {
    p('fixture.dart:513:14 Gtctrl_2__listen_async.g');
    return s;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:519:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__listen_async();
  o.s = a;
  final r = o.g;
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

class Gtctrl_2__awaitfor {
  String s = "";
  String get g {
    p('fixture.dart:547:14 Gtctrl_2__awaitfor.g');
    return s;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:553:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Gtctrl_2__awaitfor();
    o.s = a;
    final r = o.g;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__await': flow_getter_field_result__await, 'flow_getter_field_result__then': flow_getter_field_result__then, 'flow_getter_field_result__listen': flow_getter_field_result__listen, 'flow_getter_field_result__listen_async': flow_getter_field_result__listen_async, 'flow_getter_field_result__awaitfor': flow_getter_field_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_getter_field_result_string__await': flow_getter_field_result_string__await, 'flow_getter_field_result_string__then': flow_getter_field_result_string__then, 'flow_getter_field_result_string__listen': flow_getter_field_result_string__listen, 'flow_getter_field_result_string__listen_async': flow_getter_field_result_string__listen_async, 'flow_getter_field_result_string__awaitfor': flow_getter_field_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
