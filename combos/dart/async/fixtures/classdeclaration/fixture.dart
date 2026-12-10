import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg__await {
  int give(int v) {
    p('fixture.dart:12:7 Heldflow_class_method_arg__await.give');
    return v;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__await();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__await() async {
  p('fixture.dart:27:14 flow_class_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Heldflow_class_method_arg__then {
  int give(int v) {
    p('fixture.dart:34:7 Heldflow_class_method_arg__then.give');
    return v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__then();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__then() async {
  p('fixture.dart:49:14 flow_class_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Heldflow_class_method_arg__listen {
  int give(int v) {
    p('fixture.dart:57:7 Heldflow_class_method_arg__listen.give');
    return v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__listen();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__listen() async {
  p('fixture.dart:72:14 flow_class_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldflow_class_method_arg__listen_async {
  int give(int v) {
    p('fixture.dart:89:7 Heldflow_class_method_arg__listen_async.give');
    return v;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:95:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__listen_async();
  final r = h.give(a);
  sink(r);
}

Future<void> flow_class_method_arg__listen_async() async {
  p('fixture.dart:104:14 flow_class_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:109:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldflow_class_method_arg__awaitfor {
  int give(int v) {
    p('fixture.dart:121:7 Heldflow_class_method_arg__awaitfor.give');
    return v;
  }
}

Future<void> flow_class_method_arg__awaitfor() async {
  p('fixture.dart:127:14 flow_class_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__awaitfor();
    final r = h.give(a);
    sink(r);
  }
}

class Heldctrl_1__await {
  int give(int v) {
    p('fixture.dart:141:7 Heldctrl_1__await.give');
    return v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:147:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__await();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:156:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Heldctrl_1__then {
  int give(int v) {
    p('fixture.dart:163:7 Heldctrl_1__then.give');
    return v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__then();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:178:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Heldctrl_1__listen {
  int give(int v) {
    p('fixture.dart:186:7 Heldctrl_1__listen.give');
    return v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:192:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__listen();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:201:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:206:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldctrl_1__listen_async {
  int give(int v) {
    p('fixture.dart:218:7 Heldctrl_1__listen_async.give');
    return v;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:224:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__listen_async();
  final r = h.give(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:233:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldctrl_1__awaitfor {
  int give(int v) {
    p('fixture.dart:250:7 Heldctrl_1__awaitfor.give');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:256:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__awaitfor();
    final r = h.give(a);
    sink(r);
  }
}

class Heldflow_class_method_arg_string__await {
  String give(String v) {
    p('fixture.dart:270:10 Heldflow_class_method_arg_string__await.give');
    return v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:276:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__await();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__await() async {
  p('fixture.dart:285:14 flow_class_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Heldflow_class_method_arg_string__then {
  String give(String v) {
    p('fixture.dart:292:10 Heldflow_class_method_arg_string__then.give');
    return v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:298:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__then();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__then() async {
  p('fixture.dart:307:14 flow_class_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Heldflow_class_method_arg_string__listen {
  String give(String v) {
    p('fixture.dart:315:10 Heldflow_class_method_arg_string__listen.give');
    return v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:321:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__listen();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__listen() async {
  p('fixture.dart:330:14 flow_class_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:335:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldflow_class_method_arg_string__listen_async {
  String give(String v) {
    p('fixture.dart:347:10 Heldflow_class_method_arg_string__listen_async.give');
    return v;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:353:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__listen_async();
  final r = h.give(a);
  sinkString(r);
}

Future<void> flow_class_method_arg_string__listen_async() async {
  p('fixture.dart:362:14 flow_class_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:367:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldflow_class_method_arg_string__awaitfor {
  String give(String v) {
    p('fixture.dart:379:10 Heldflow_class_method_arg_string__awaitfor.give');
    return v;
  }
}

Future<void> flow_class_method_arg_string__awaitfor() async {
  p('fixture.dart:385:14 flow_class_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = Heldflow_class_method_arg_string__awaitfor();
    final r = h.give(a);
    sinkString(r);
  }
}

class Heldctrl_2__await {
  String give(String v) {
    p('fixture.dart:399:10 Heldctrl_2__await.give');
    return v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:405:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__await();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:414:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Heldctrl_2__then {
  String give(String v) {
    p('fixture.dart:421:10 Heldctrl_2__then.give');
    return v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:427:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__then();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:436:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Heldctrl_2__listen {
  String give(String v) {
    p('fixture.dart:444:10 Heldctrl_2__listen.give');
    return v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:450:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__listen();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:459:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:464:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldctrl_2__listen_async {
  String give(String v) {
    p('fixture.dart:476:10 Heldctrl_2__listen_async.give');
    return v;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:482:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__listen_async();
  final r = h.give(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:491:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:496:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Heldctrl_2__awaitfor {
  String give(String v) {
    p('fixture.dart:508:10 Heldctrl_2__awaitfor.give');
    return v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:514:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = Heldctrl_2__awaitfor();
    final r = h.give(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg__await': flow_class_method_arg__await, 'flow_class_method_arg__then': flow_class_method_arg__then, 'flow_class_method_arg__listen': flow_class_method_arg__listen, 'flow_class_method_arg__listen_async': flow_class_method_arg__listen_async, 'flow_class_method_arg__awaitfor': flow_class_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_class_method_arg_string__await': flow_class_method_arg_string__await, 'flow_class_method_arg_string__then': flow_class_method_arg_string__then, 'flow_class_method_arg_string__listen': flow_class_method_arg_string__listen, 'flow_class_method_arg_string__listen_async': flow_class_method_arg_string__listen_async, 'flow_class_method_arg_string__awaitfor': flow_class_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
