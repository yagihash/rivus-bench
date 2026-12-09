import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_then__await() async {
  p('fixture.dart:25:14 flow_when_then__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:31:14 ctxThenE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_then__then() async {
  p('fixture.dart:45:14 flow_when_then__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:52:14 ctxListenE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_then__listen() async {
  p('fixture.dart:66:14 flow_when_then__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:71:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_when_then__awaitfor() async {
  p('fixture.dart:82:14 flow_when_then__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_guard__await() async {
  p('fixture.dart:114:14 flow_when_guard__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_guard__then() async {
  p('fixture.dart:134:14 flow_when_guard__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:141:14 ctxListenI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> flow_when_guard__listen() async {
  p('fixture.dart:155:14 flow_when_guard__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:160:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_when_guard__awaitfor() async {
  p('fixture.dart:171:14 flow_when_guard__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxAwaitC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:203:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxThenC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:223:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxListenC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:244:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:249:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:260:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:278:14 ctxAwaitSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

Future<void> flow_when_then_string__await() async {
  p('fixture.dart:292:14 flow_when_then_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:298:14 ctxThenSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

Future<void> flow_when_then_string__then() async {
  p('fixture.dart:312:14 flow_when_then_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:319:14 ctxListenSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

Future<void> flow_when_then_string__listen() async {
  p('fixture.dart:333:14 flow_when_then_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:338:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_when_then_string__awaitfor() async {
  p('fixture.dart:349:14 flow_when_then_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:367:14 ctxAwaitSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:381:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:387:14 ctxThenSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:401:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:408:14 ctxListenSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:422:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:427:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:438:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = "c20";
      default:
        break;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_when_then__await': flow_when_then__await, 'flow_when_then__then': flow_when_then__then, 'flow_when_then__listen': flow_when_then__listen, 'flow_when_then__awaitfor': flow_when_then__awaitfor, 'flow_when_guard__await': flow_when_guard__await, 'flow_when_guard__then': flow_when_guard__then, 'flow_when_guard__listen': flow_when_guard__listen, 'flow_when_guard__awaitfor': flow_when_guard__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_when_then_string__await': flow_when_then_string__await, 'flow_when_then_string__then': flow_when_then_string__then, 'flow_when_then_string__listen': flow_when_then_string__listen, 'flow_when_then_string__awaitfor': flow_when_then_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
