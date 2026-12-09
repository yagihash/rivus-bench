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
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> flow_declared_element__await() async {
  p('fixture.dart:22:14 flow_declared_element__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:28:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> flow_declared_element__then() async {
  p('fixture.dart:39:14 flow_declared_element__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> flow_declared_element__listen() async {
  p('fixture.dart:57:14 flow_declared_element__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_declared_element__awaitfor() async {
  p('fixture.dart:68:14 flow_declared_element__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:83:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:94:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:111:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:118:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in [a]) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:129:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:140:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in [a]) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:155:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_declared_element_string__await() async {
  p('fixture.dart:166:14 flow_declared_element_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:172:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_declared_element_string__then() async {
  p('fixture.dart:183:14 flow_declared_element_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:190:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_declared_element_string__listen() async {
  p('fixture.dart:201:14 flow_declared_element_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_declared_element_string__awaitfor() async {
  p('fixture.dart:212:14 flow_declared_element_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in [a]) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:227:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:238:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:244:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:255:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:262:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in [a]) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:273:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:284:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in [a]) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_declared_element__await': flow_declared_element__await, 'flow_declared_element__then': flow_declared_element__then, 'flow_declared_element__listen': flow_declared_element__listen, 'flow_declared_element__awaitfor': flow_declared_element__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_declared_element_string__await': flow_declared_element_string__await, 'flow_declared_element_string__then': flow_declared_element_string__then, 'flow_declared_element_string__listen': flow_declared_element_string__listen, 'flow_declared_element_string__awaitfor': flow_declared_element_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
