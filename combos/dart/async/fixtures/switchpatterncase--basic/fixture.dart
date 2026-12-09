import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_or__await() async {
  p('fixture.dart:28:14 flow_patcase_or__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:34:14 ctxThenE');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_or__then() async {
  p('fixture.dart:51:14 flow_patcase_or__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxListenE');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_or__listen() async {
  p('fixture.dart:75:14 flow_patcase_or__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:80:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_patcase_or__awaitfor() async {
  p('fixture.dart:91:14 flow_patcase_or__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = 40;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:112:14 ctxAwaitI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_scrutinee__await() async {
  p('fixture.dart:129:14 flow_patcase_scrutinee__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:135:14 ctxThenI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_scrutinee__then() async {
  p('fixture.dart:152:14 flow_patcase_scrutinee__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:159:14 ctxListenI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_patcase_scrutinee__listen() async {
  p('fixture.dart:176:14 flow_patcase_scrutinee__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:181:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_patcase_scrutinee__awaitfor() async {
  p('fixture.dart:192:14 flow_patcase_scrutinee__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = ctxSrc;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:213:14 ctxAwaitC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:230:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:236:14 ctxThenC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:253:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:260:14 ctxListenC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:277:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:282:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:293:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:314:14 ctxAwaitSE');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_patcase_or_string__await() async {
  p('fixture.dart:331:14 flow_patcase_or_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:337:14 ctxThenSE');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_patcase_or_string__then() async {
  p('fixture.dart:354:14 flow_patcase_or_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:361:14 ctxListenSE');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_patcase_or_string__listen() async {
  p('fixture.dart:378:14 flow_patcase_or_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:383:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_patcase_or_string__awaitfor() async {
  p('fixture.dart:394:14 flow_patcase_or_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final s = 40;
    final u = "c50";
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:415:14 ctxAwaitSC');
  var x = "";
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:432:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:438:14 ctxThenSC');
  var x = "";
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:455:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:462:14 ctxListenSC');
  var x = "";
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:479:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:484:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:495:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = "c10";
      case > 5:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_patcase_or__await': flow_patcase_or__await, 'flow_patcase_or__then': flow_patcase_or__then, 'flow_patcase_or__listen': flow_patcase_or__listen, 'flow_patcase_or__awaitfor': flow_patcase_or__awaitfor, 'flow_patcase_scrutinee__await': flow_patcase_scrutinee__await, 'flow_patcase_scrutinee__then': flow_patcase_scrutinee__then, 'flow_patcase_scrutinee__listen': flow_patcase_scrutinee__listen, 'flow_patcase_scrutinee__awaitfor': flow_patcase_scrutinee__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_patcase_or_string__await': flow_patcase_or_string__await, 'flow_patcase_or_string__then': flow_patcase_or_string__then, 'flow_patcase_or_string__listen': flow_patcase_or_string__listen, 'flow_patcase_or_string__awaitfor': flow_patcase_or_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
