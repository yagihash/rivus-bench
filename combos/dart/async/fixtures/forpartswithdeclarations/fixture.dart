import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_first__await() async {
  p('fixture.dart:23:14 flow_forparts_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_first__then() async {
  p('fixture.dart:41:14 flow_forparts_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_first__listen() async {
  p('fixture.dart:60:14 flow_forparts_first__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_forparts_first__awaitfor() async {
  p('fixture.dart:71:14 flow_forparts_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:87:14 ctxAwaitI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_cond__await() async {
  p('fixture.dart:99:14 flow_forparts_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:105:14 ctxThenI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_cond__then() async {
  p('fixture.dart:117:14 flow_forparts_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:124:14 ctxListenI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> flow_forparts_cond__listen() async {
  p('fixture.dart:136:14 flow_forparts_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_forparts_cond__awaitfor() async {
  p('fixture.dart:147:14 flow_forparts_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:175:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:181:14 ctxThenC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:193:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:200:14 ctxListenC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:212:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:223:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitSE');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = ctxSrc, j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> flow_forparts_first_string__await() async {
  p('fixture.dart:251:14 flow_forparts_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:257:14 ctxThenSE');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = ctxSrc, j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> flow_forparts_first_string__then() async {
  p('fixture.dart:269:14 flow_forparts_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:276:14 ctxListenSE');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = ctxSrc, j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> flow_forparts_first_string__listen() async {
  p('fixture.dart:288:14 flow_forparts_first_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_forparts_first_string__awaitfor() async {
  p('fixture.dart:299:14 flow_forparts_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c30";
    final c = 40;
    final u = "c50";
    for (var i = ctxSrc, j = "c20"; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:315:14 ctxAwaitSC');
  var x = "c30";
  final c = 40;
  final u = ctxSrc;
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:327:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:333:14 ctxThenSC');
  var x = "c30";
  final c = 40;
  final u = ctxSrc;
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:345:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:352:14 ctxListenSC');
  var x = "c30";
  final c = 40;
  final u = ctxSrc;
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:364:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:375:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c30";
    final c = 40;
    final u = ctxSrc;
    for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first__await': flow_forparts_first__await, 'flow_forparts_first__then': flow_forparts_first__then, 'flow_forparts_first__listen': flow_forparts_first__listen, 'flow_forparts_first__awaitfor': flow_forparts_first__awaitfor, 'flow_forparts_cond__await': flow_forparts_cond__await, 'flow_forparts_cond__then': flow_forparts_cond__then, 'flow_forparts_cond__listen': flow_forparts_cond__listen, 'flow_forparts_cond__awaitfor': flow_forparts_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_forparts_first_string__await': flow_forparts_first_string__await, 'flow_forparts_first_string__then': flow_forparts_first_string__then, 'flow_forparts_first_string__listen': flow_forparts_first_string__listen, 'flow_forparts_first_string__awaitfor': flow_forparts_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
