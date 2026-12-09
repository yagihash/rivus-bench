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
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

Future<void> flow_andpat_then__await() async {
  p('fixture.dart:22:14 flow_andpat_then__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:28:14 ctxThenE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

Future<void> flow_andpat_then__then() async {
  p('fixture.dart:39:14 flow_andpat_then__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

Future<void> flow_andpat_then__listen() async {
  p('fixture.dart:57:14 flow_andpat_then__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_andpat_then__awaitfor() async {
  p('fixture.dart:68:14 flow_andpat_then__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:83:14 ctxAwaitI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> flow_andpat_decide__await() async {
  p('fixture.dart:94:14 flow_andpat_decide__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:100:14 ctxThenI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> flow_andpat_decide__then() async {
  p('fixture.dart:111:14 flow_andpat_decide__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:118:14 ctxListenI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> flow_andpat_decide__listen() async {
  p('fixture.dart:129:14 flow_andpat_decide__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_andpat_decide__awaitfor() async {
  p('fixture.dart:140:14 flow_andpat_decide__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxAwaitC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:166:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:172:14 ctxThenC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:183:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:190:14 ctxListenC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:201:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:212:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = 20;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:227:14 ctxAwaitSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

Future<void> flow_andpat_then_string__await() async {
  p('fixture.dart:238:14 flow_andpat_then_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxThenSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

Future<void> flow_andpat_then_string__then() async {
  p('fixture.dart:255:14 flow_andpat_then_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:262:14 ctxListenSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

Future<void> flow_andpat_then_string__listen() async {
  p('fixture.dart:273:14 flow_andpat_then_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_andpat_then_string__awaitfor() async {
  p('fixture.dart:284:14 flow_andpat_then_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = "c40";
    if (o case >= 0 && < 100) {
      r = ctxSrc;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:299:14 ctxAwaitSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:310:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:316:14 ctxThenSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:327:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:334:14 ctxListenSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:345:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:356:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = d() ? 30 : -1;
    var r = "c10";
    final u = ctxSrc;
    if (o case >= 0 && < 100) {
      r = "c20";
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_andpat_then__await': flow_andpat_then__await, 'flow_andpat_then__then': flow_andpat_then__then, 'flow_andpat_then__listen': flow_andpat_then__listen, 'flow_andpat_then__awaitfor': flow_andpat_then__awaitfor, 'flow_andpat_decide__await': flow_andpat_decide__await, 'flow_andpat_decide__then': flow_andpat_decide__then, 'flow_andpat_decide__listen': flow_andpat_decide__listen, 'flow_andpat_decide__awaitfor': flow_andpat_decide__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_andpat_then_string__await': flow_andpat_then_string__await, 'flow_andpat_then_string__then': flow_andpat_then_string__then, 'flow_andpat_then_string__listen': flow_andpat_then_string__listen, 'flow_andpat_then_string__awaitfor': flow_andpat_then_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
