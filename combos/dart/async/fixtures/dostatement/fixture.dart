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
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__await() async {
  p('fixture.dart:24:14 flow_do_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__then() async {
  p('fixture.dart:43:14 flow_do_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_first__listen() async {
  p('fixture.dart:63:14 flow_do_first__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_first__awaitfor() async {
  p('fixture.dart:79:14 flow_do_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      x = n == 0 ? ctxSrc : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:96:14 ctxAwaitI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__await() async {
  p('fixture.dart:109:14 flow_do_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:115:14 ctxThenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__then() async {
  p('fixture.dart:128:14 flow_do_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:135:14 ctxListenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> flow_do_cond__listen() async {
  p('fixture.dart:148:14 flow_do_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:153:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_cond__awaitfor() async {
  p('fixture.dart:164:14 flow_do_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      x = n == 0 ? 10 : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:181:14 ctxAwaitC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:194:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:200:14 ctxThenC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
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
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:233:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:249:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      x = n == 0 ? 10 : 20;
      n++;
    } while (n < 2 && c >= 0 && d());
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxAwaitSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__await() async {
  p('fixture.dart:279:14 flow_do_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:285:14 ctxThenSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__then() async {
  p('fixture.dart:298:14 flow_do_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:305:14 ctxListenSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> flow_do_first_string__listen() async {
  p('fixture.dart:318:14 flow_do_first_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:323:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_do_first_string__awaitfor() async {
  p('fixture.dart:334:14 flow_do_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      x = n == 0 ? ctxSrc : "c20";
      n++;
    } while (n < 2 && c >= 0 && d());
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:351:14 ctxAwaitSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:364:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:370:14 ctxThenSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:383:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:390:14 ctxListenSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:403:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:408:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:419:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      x = n == 0 ? "c10" : "c20";
      n++;
    } while (n < 2 && c >= 0 && d());
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_do_first__await': flow_do_first__await, 'flow_do_first__then': flow_do_first__then, 'flow_do_first__listen': flow_do_first__listen, 'flow_do_first__awaitfor': flow_do_first__awaitfor, 'flow_do_cond__await': flow_do_cond__await, 'flow_do_cond__then': flow_do_cond__then, 'flow_do_cond__listen': flow_do_cond__listen, 'flow_do_cond__awaitfor': flow_do_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_do_first_string__await': flow_do_first_string__await, 'flow_do_first_string__then': flow_do_first_string__then, 'flow_do_first_string__listen': flow_do_first_string__listen, 'flow_do_first_string__awaitfor': flow_do_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
