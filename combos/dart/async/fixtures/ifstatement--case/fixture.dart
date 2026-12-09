import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_bound__await() async {
  p('fixture.dart:23:14 flow_ifcase_bound__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_bound__then() async {
  p('fixture.dart:41:14 flow_ifcase_bound__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_bound__listen() async {
  p('fixture.dart:60:14 flow_ifcase_bound__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:65:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_ifcase_bound__awaitfor() async {
  p('fixture.dart:76:14 flow_ifcase_bound__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:92:14 ctxAwaitI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_cond__await() async {
  p('fixture.dart:104:14 flow_ifcase_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:110:14 ctxThenI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_cond__then() async {
  p('fixture.dart:122:14 flow_ifcase_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:129:14 ctxListenI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_cond__listen() async {
  p('fixture.dart:141:14 flow_ifcase_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:146:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_ifcase_cond__awaitfor() async {
  p('fixture.dart:157:14 flow_ifcase_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:173:14 ctxAwaitC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:185:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:191:14 ctxThenC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:203:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:210:14 ctxListenC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:222:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:227:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:238:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:254:14 ctxAwaitSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> flow_ifcase_bound_string__await() async {
  p('fixture.dart:266:14 flow_ifcase_bound_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:272:14 ctxThenSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> flow_ifcase_bound_string__then() async {
  p('fixture.dart:284:14 flow_ifcase_bound_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:291:14 ctxListenSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> flow_ifcase_bound_string__listen() async {
  p('fixture.dart:303:14 flow_ifcase_bound_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:308:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_ifcase_bound_string__awaitfor() async {
  p('fixture.dart:319:14 flow_ifcase_bound_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    var x = "c20";
    final c = 30;
    final u = "c40";
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:335:14 ctxAwaitSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:347:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:353:14 ctxThenSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:365:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:372:14 ctxListenSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:384:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:389:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:400:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    var x = "c20";
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifcase_bound__await': flow_ifcase_bound__await, 'flow_ifcase_bound__then': flow_ifcase_bound__then, 'flow_ifcase_bound__listen': flow_ifcase_bound__listen, 'flow_ifcase_bound__awaitfor': flow_ifcase_bound__awaitfor, 'flow_ifcase_cond__await': flow_ifcase_cond__await, 'flow_ifcase_cond__then': flow_ifcase_cond__then, 'flow_ifcase_cond__listen': flow_ifcase_cond__listen, 'flow_ifcase_cond__awaitfor': flow_ifcase_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_ifcase_bound_string__await': flow_ifcase_bound_string__await, 'flow_ifcase_bound_string__then': flow_ifcase_bound_string__then, 'flow_ifcase_bound_string__listen': flow_ifcase_bound_string__listen, 'flow_ifcase_bound_string__awaitfor': flow_ifcase_bound_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
