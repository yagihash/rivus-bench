import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Wmflow_mixin_super_arg__await.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__await with Wmflow_mixin_super_arg__await {}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__await() async {
  p('fixture.dart:29:14 flow_mixin_super_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

mixin Wmflow_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:36:7 Wmflow_mixin_super_arg__then.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__then with Wmflow_mixin_super_arg__then {}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__then() async {
  p('fixture.dart:53:14 flow_mixin_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

mixin Wmflow_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:61:7 Wmflow_mixin_super_arg__listen.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__listen with Wmflow_mixin_super_arg__listen {}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:69:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__listen() async {
  p('fixture.dart:78:14 flow_mixin_super_arg__listen');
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

mixin Wmflow_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:95:7 Wmflow_mixin_super_arg__listen_async.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__listen_async with Wmflow_mixin_super_arg__listen_async {}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:103:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_super_arg__listen_async() async {
  p('fixture.dart:112:14 flow_mixin_super_arg__listen_async');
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

mixin Wmflow_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:129:7 Wmflow_mixin_super_arg__awaitfor.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__awaitfor with Wmflow_mixin_super_arg__awaitfor {}

Future<void> flow_mixin_super_arg__awaitfor() async {
  p('fixture.dart:137:14 flow_mixin_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

mixin Wmctrl_1__await {
  int pass(int v) {
    p('fixture.dart:151:7 Wmctrl_1__await.pass');
    return v;
  }
}

class Whctrl_1__await with Wmctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:159:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

mixin Wmctrl_1__then {
  int pass(int v) {
    p('fixture.dart:175:7 Wmctrl_1__then.pass');
    return v;
  }
}

class Whctrl_1__then with Wmctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:183:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

mixin Wmctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:200:7 Wmctrl_1__listen.pass');
    return v;
  }
}

class Whctrl_1__listen with Wmctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:208:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__listen();
  final r = h.pass(a);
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

mixin Wmctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:234:7 Wmctrl_1__listen_async.pass');
    return v;
  }
}

class Whctrl_1__listen_async with Wmctrl_1__listen_async {}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:242:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__listen_async();
  final r = h.pass(a);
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

mixin Wmctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:268:7 Wmctrl_1__awaitfor.pass');
    return v;
  }
}

class Whctrl_1__awaitfor with Wmctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:276:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

mixin Wmflow_mixin_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:290:10 Wmflow_mixin_super_arg_string__await.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__await with Wmflow_mixin_super_arg_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:298:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__await() async {
  p('fixture.dart:307:14 flow_mixin_super_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

mixin Wmflow_mixin_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:314:10 Wmflow_mixin_super_arg_string__then.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__then with Wmflow_mixin_super_arg_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:322:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__then() async {
  p('fixture.dart:331:14 flow_mixin_super_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

mixin Wmflow_mixin_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:339:10 Wmflow_mixin_super_arg_string__listen.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__listen with Wmflow_mixin_super_arg_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:347:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__listen() async {
  p('fixture.dart:356:14 flow_mixin_super_arg_string__listen');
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

mixin Wmflow_mixin_super_arg_string__listen_async {
  String pass(String v) {
    p('fixture.dart:373:10 Wmflow_mixin_super_arg_string__listen_async.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__listen_async with Wmflow_mixin_super_arg_string__listen_async {}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:381:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_super_arg_string__listen_async() async {
  p('fixture.dart:390:14 flow_mixin_super_arg_string__listen_async');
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

mixin Wmflow_mixin_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:407:10 Wmflow_mixin_super_arg_string__awaitfor.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__awaitfor with Wmflow_mixin_super_arg_string__awaitfor {}

Future<void> flow_mixin_super_arg_string__awaitfor() async {
  p('fixture.dart:415:14 flow_mixin_super_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = Whflow_mixin_super_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

mixin Wmctrl_2__await {
  String pass(String v) {
    p('fixture.dart:429:10 Wmctrl_2__await.pass');
    return v;
  }
}

class Whctrl_2__await with Wmctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:437:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:446:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

mixin Wmctrl_2__then {
  String pass(String v) {
    p('fixture.dart:453:10 Wmctrl_2__then.pass');
    return v;
  }
}

class Whctrl_2__then with Wmctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:461:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:470:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

mixin Wmctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:478:10 Wmctrl_2__listen.pass');
    return v;
  }
}

class Whctrl_2__listen with Wmctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:486:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__listen();
  final r = h.pass(a);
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

mixin Wmctrl_2__listen_async {
  String pass(String v) {
    p('fixture.dart:512:10 Wmctrl_2__listen_async.pass');
    return v;
  }
}

class Whctrl_2__listen_async with Wmctrl_2__listen_async {}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:520:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__listen_async();
  final r = h.pass(a);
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

mixin Wmctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:546:10 Wmctrl_2__awaitfor.pass');
    return v;
  }
}

class Whctrl_2__awaitfor with Wmctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:554:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = Whctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__await': flow_mixin_super_arg__await, 'flow_mixin_super_arg__then': flow_mixin_super_arg__then, 'flow_mixin_super_arg__listen': flow_mixin_super_arg__listen, 'flow_mixin_super_arg__listen_async': flow_mixin_super_arg__listen_async, 'flow_mixin_super_arg__awaitfor': flow_mixin_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_mixin_super_arg_string__await': flow_mixin_super_arg_string__await, 'flow_mixin_super_arg_string__then': flow_mixin_super_arg_string__then, 'flow_mixin_super_arg_string__listen': flow_mixin_super_arg_string__listen, 'flow_mixin_super_arg_string__listen_async': flow_mixin_super_arg_string__listen_async, 'flow_mixin_super_arg_string__awaitfor': flow_mixin_super_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
