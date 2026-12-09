import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_await_for_elem__await(int v) async* {
  p('fixture.dart:11:13 genflow_await_for_elem__await');
  yield v;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__await(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_await_for_elem__await() async {
  p('fixture.dart:27:14 flow_await_for_elem__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Stream<int> genflow_await_for_elem__then(int v) async* {
  p('fixture.dart:33:13 genflow_await_for_elem__then');
  yield v;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__then(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_await_for_elem__then() async {
  p('fixture.dart:49:14 flow_await_for_elem__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Stream<int> genflow_await_for_elem__listen(int v) async* {
  p('fixture.dart:56:13 genflow_await_for_elem__listen');
  yield v;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__listen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_await_for_elem__listen() async {
  p('fixture.dart:72:14 flow_await_for_elem__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Stream<int> genflow_await_for_elem__awaitfor(int v) async* {
  p('fixture.dart:83:13 genflow_await_for_elem__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem__awaitfor() async {
  p('fixture.dart:88:14 flow_await_for_elem__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in genflow_await_for_elem__awaitfor(a)) {
      r = x;
    }
    sink(r);
  }
}

Stream<int> genctrl_1__await(int v) async* {
  p('fixture.dart:103:13 genctrl_1__await');
  yield v;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__await(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:119:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Stream<int> genctrl_1__then(int v) async* {
  p('fixture.dart:125:13 genctrl_1__then');
  yield v;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__then(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:141:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Stream<int> genctrl_1__listen(int v) async* {
  p('fixture.dart:148:13 genctrl_1__listen');
  yield v;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__listen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:164:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Stream<int> genctrl_1__awaitfor(int v) async* {
  p('fixture.dart:175:13 genctrl_1__awaitfor');
  yield v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:180:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in genctrl_1__awaitfor(a)) {
      r = x;
    }
    sink(r);
  }
}

Stream<String> genflow_await_for_elem_string__await(String v) async* {
  p('fixture.dart:195:16 genflow_await_for_elem_string__await');
  yield v;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string__await(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_await_for_elem_string__await() async {
  p('fixture.dart:211:14 flow_await_for_elem_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Stream<String> genflow_await_for_elem_string__then(String v) async* {
  p('fixture.dart:217:16 genflow_await_for_elem_string__then');
  yield v;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:222:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string__then(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_await_for_elem_string__then() async {
  p('fixture.dart:233:14 flow_await_for_elem_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Stream<String> genflow_await_for_elem_string__listen(String v) async* {
  p('fixture.dart:240:16 genflow_await_for_elem_string__listen');
  yield v;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:245:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string__listen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_await_for_elem_string__listen() async {
  p('fixture.dart:256:14 flow_await_for_elem_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Stream<String> genflow_await_for_elem_string__awaitfor(String v) async* {
  p('fixture.dart:267:16 genflow_await_for_elem_string__awaitfor');
  yield v;
}

Future<void> flow_await_for_elem_string__awaitfor() async {
  p('fixture.dart:272:14 flow_await_for_elem_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in genflow_await_for_elem_string__awaitfor(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Stream<String> genctrl_2__await(String v) async* {
  p('fixture.dart:287:16 genctrl_2__await');
  yield v;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:292:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in genctrl_2__await(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:303:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Stream<String> genctrl_2__then(String v) async* {
  p('fixture.dart:309:16 genctrl_2__then');
  yield v;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:314:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in genctrl_2__then(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:325:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Stream<String> genctrl_2__listen(String v) async* {
  p('fixture.dart:332:16 genctrl_2__listen');
  yield v;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:337:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in genctrl_2__listen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:348:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Stream<String> genctrl_2__awaitfor(String v) async* {
  p('fixture.dart:359:16 genctrl_2__awaitfor');
  yield v;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:364:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in genctrl_2__awaitfor(a)) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__await': flow_await_for_elem__await, 'flow_await_for_elem__then': flow_await_for_elem__then, 'flow_await_for_elem__listen': flow_await_for_elem__listen, 'flow_await_for_elem__awaitfor': flow_await_for_elem__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_await_for_elem_string__await': flow_await_for_elem_string__await, 'flow_await_for_elem_string__then': flow_await_for_elem_string__then, 'flow_await_for_elem_string__listen': flow_await_for_elem_string__listen, 'flow_await_for_elem_string__awaitfor': flow_await_for_elem_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
