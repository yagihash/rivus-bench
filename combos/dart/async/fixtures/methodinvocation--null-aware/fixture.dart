import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__await {
  int m(int a) {
    p('fixture.dart:12:7 Fxflow_null_aware_arg__await.m');
    return a;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__await();
  final Fxflow_null_aware_arg__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__await() async {
  p('fixture.dart:29:14 flow_null_aware_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_null_aware_arg__then {
  int m(int a) {
    p('fixture.dart:36:7 Fxflow_null_aware_arg__then.m');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__then();
  final Fxflow_null_aware_arg__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__then() async {
  p('fixture.dart:53:14 flow_null_aware_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_null_aware_arg__listen {
  int m(int a) {
    p('fixture.dart:61:7 Fxflow_null_aware_arg__listen.m');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__listen();
  final Fxflow_null_aware_arg__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__listen() async {
  p('fixture.dart:78:14 flow_null_aware_arg__listen');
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

class Fxflow_null_aware_arg__listen_async {
  int m(int a) {
    p('fixture.dart:95:7 Fxflow_null_aware_arg__listen_async.m');
    return a;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:101:14 ctxListenAE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__listen_async();
  final Fxflow_null_aware_arg__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__listen_async() async {
  p('fixture.dart:112:14 flow_null_aware_arg__listen_async');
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

class Fxflow_null_aware_arg__awaitfor {
  int m(int a) {
    p('fixture.dart:129:7 Fxflow_null_aware_arg__awaitfor.m');
    return a;
  }
}

Future<void> flow_null_aware_arg__awaitfor() async {
  p('fixture.dart:135:14 flow_null_aware_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__awaitfor();
    final Fxflow_null_aware_arg__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class Fxflow_null_aware_cond__await {
  int m(int a) {
    p('fixture.dart:151:7 Fxflow_null_aware_cond__await.m');
    return a;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:157:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__await();
  final Fxflow_null_aware_cond__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:168:14 flow_null_aware_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fxflow_null_aware_cond__then {
  int m(int a) {
    p('fixture.dart:175:7 Fxflow_null_aware_cond__then.m');
    return a;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:181:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__then();
  final Fxflow_null_aware_cond__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:192:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fxflow_null_aware_cond__listen {
  int m(int a) {
    p('fixture.dart:200:7 Fxflow_null_aware_cond__listen.m');
    return a;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:206:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__listen();
  final Fxflow_null_aware_cond__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:217:14 flow_null_aware_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_cond__listen_async {
  int m(int a) {
    p('fixture.dart:234:7 Fxflow_null_aware_cond__listen_async.m');
    return a;
  }
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:240:14 ctxListenAI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__listen_async();
  final Fxflow_null_aware_cond__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:251:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_cond__awaitfor {
  int m(int a) {
    p('fixture.dart:268:7 Fxflow_null_aware_cond__awaitfor.m');
    return a;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:274:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__awaitfor();
    final Fxflow_null_aware_cond__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class Fxctrl_1__await {
  int m(int a) {
    p('fixture.dart:290:7 Fxctrl_1__await.m');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:296:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__await();
  final Fxctrl_1__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:307:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int m(int a) {
    p('fixture.dart:314:7 Fxctrl_1__then.m');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:320:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__then();
  final Fxctrl_1__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:331:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fxctrl_1__listen {
  int m(int a) {
    p('fixture.dart:339:7 Fxctrl_1__listen.m');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:345:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__listen();
  final Fxctrl_1__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:356:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:361:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_1__listen_async {
  int m(int a) {
    p('fixture.dart:373:7 Fxctrl_1__listen_async.m');
    return a;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:379:14 ctxListenAC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__listen_async();
  final Fxctrl_1__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:390:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:395:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_1__awaitfor {
  int m(int a) {
    p('fixture.dart:407:7 Fxctrl_1__awaitfor.m');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:413:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__awaitfor();
    final Fxctrl_1__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class Fxflow_null_aware_arg_string__await {
  String m(String a) {
    p('fixture.dart:429:10 Fxflow_null_aware_arg_string__await.m');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:435:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__await();
  final Fxflow_null_aware_arg_string__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__await() async {
  p('fixture.dart:446:14 flow_null_aware_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_null_aware_arg_string__then {
  String m(String a) {
    p('fixture.dart:453:10 Fxflow_null_aware_arg_string__then.m');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:459:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__then();
  final Fxflow_null_aware_arg_string__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__then() async {
  p('fixture.dart:470:14 flow_null_aware_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_null_aware_arg_string__listen {
  String m(String a) {
    p('fixture.dart:478:10 Fxflow_null_aware_arg_string__listen.m');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:484:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__listen();
  final Fxflow_null_aware_arg_string__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__listen() async {
  p('fixture.dart:495:14 flow_null_aware_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:500:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_arg_string__listen_async {
  String m(String a) {
    p('fixture.dart:512:10 Fxflow_null_aware_arg_string__listen_async.m');
    return a;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:518:14 ctxListenASE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__listen_async();
  final Fxflow_null_aware_arg_string__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__listen_async() async {
  p('fixture.dart:529:14 flow_null_aware_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:534:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxflow_null_aware_arg_string__awaitfor {
  String m(String a) {
    p('fixture.dart:546:10 Fxflow_null_aware_arg_string__awaitfor.m');
    return a;
  }
}

Future<void> flow_null_aware_arg_string__awaitfor() async {
  p('fixture.dart:552:14 flow_null_aware_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__awaitfor();
    final Fxflow_null_aware_arg_string__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

class Fxctrl_2__await {
  String m(String a) {
    p('fixture.dart:568:10 Fxctrl_2__await.m');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:574:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__await();
  final Fxctrl_2__await? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:585:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String m(String a) {
    p('fixture.dart:592:10 Fxctrl_2__then.m');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:598:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__then();
  final Fxctrl_2__then? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:609:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fxctrl_2__listen {
  String m(String a) {
    p('fixture.dart:617:10 Fxctrl_2__listen.m');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:623:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__listen();
  final Fxctrl_2__listen? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:634:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:639:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_2__listen_async {
  String m(String a) {
    p('fixture.dart:651:10 Fxctrl_2__listen_async.m');
    return a;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:657:14 ctxListenASC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__listen_async();
  final Fxctrl_2__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:668:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:673:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fxctrl_2__awaitfor {
  String m(String a) {
    p('fixture.dart:685:10 Fxctrl_2__awaitfor.m');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:691:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__awaitfor();
    final Fxctrl_2__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__await': flow_null_aware_arg__await, 'flow_null_aware_arg__then': flow_null_aware_arg__then, 'flow_null_aware_arg__listen': flow_null_aware_arg__listen, 'flow_null_aware_arg__listen_async': flow_null_aware_arg__listen_async, 'flow_null_aware_arg__awaitfor': flow_null_aware_arg__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_null_aware_arg_string__await': flow_null_aware_arg_string__await, 'flow_null_aware_arg_string__then': flow_null_aware_arg_string__then, 'flow_null_aware_arg_string__listen': flow_null_aware_arg_string__listen, 'flow_null_aware_arg_string__listen_async': flow_null_aware_arg_string__listen_async, 'flow_null_aware_arg_string__awaitfor': flow_null_aware_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
