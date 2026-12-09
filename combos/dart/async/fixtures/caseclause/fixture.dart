import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_then__await() async {
  p('fixture.dart:25:14 flow_caseclause_then__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:31:14 ctxThenE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_then__then() async {
  p('fixture.dart:45:14 flow_caseclause_then__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:52:14 ctxListenE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_then__listen() async {
  p('fixture.dart:66:14 flow_caseclause_then__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_caseclause_then__awaitfor() async {
  p('fixture.dart:77:14 flow_caseclause_then__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:95:14 ctxAwaitI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_scrutinee__await() async {
  p('fixture.dart:109:14 flow_caseclause_scrutinee__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:115:14 ctxThenI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_scrutinee__then() async {
  p('fixture.dart:129:14 flow_caseclause_scrutinee__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:136:14 ctxListenI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> flow_caseclause_scrutinee__listen() async {
  p('fixture.dart:150:14 flow_caseclause_scrutinee__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_caseclause_scrutinee__awaitfor() async {
  p('fixture.dart:161:14 flow_caseclause_scrutinee__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:179:14 ctxAwaitC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:193:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:199:14 ctxThenC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:220:14 ctxListenC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:234:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:245:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxAwaitSE');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> flow_caseclause_then_string__await() async {
  p('fixture.dart:277:14 flow_caseclause_then_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxThenSE');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> flow_caseclause_then_string__then() async {
  p('fixture.dart:297:14 flow_caseclause_then_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:304:14 ctxListenSE');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> flow_caseclause_then_string__listen() async {
  p('fixture.dart:318:14 flow_caseclause_then_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_caseclause_then_string__awaitfor() async {
  p('fixture.dart:329:14 flow_caseclause_then_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    String x;
    final s = 30;
    final u = "c40";
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = "c20";
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxAwaitSC');
  String x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:361:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:367:14 ctxThenSC');
  String x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:381:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:388:14 ctxListenSC');
  String x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:402:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:413:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    String x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = "c10";
    } else {
      x = "c20";
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_caseclause_then__await': flow_caseclause_then__await, 'flow_caseclause_then__then': flow_caseclause_then__then, 'flow_caseclause_then__listen': flow_caseclause_then__listen, 'flow_caseclause_then__awaitfor': flow_caseclause_then__awaitfor, 'flow_caseclause_scrutinee__await': flow_caseclause_scrutinee__await, 'flow_caseclause_scrutinee__then': flow_caseclause_scrutinee__then, 'flow_caseclause_scrutinee__listen': flow_caseclause_scrutinee__listen, 'flow_caseclause_scrutinee__awaitfor': flow_caseclause_scrutinee__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_caseclause_then_string__await': flow_caseclause_then_string__await, 'flow_caseclause_then_string__then': flow_caseclause_then_string__then, 'flow_caseclause_then_string__listen': flow_caseclause_then_string__listen, 'flow_caseclause_then_string__awaitfor': flow_caseclause_then_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
