import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

Future<void> flow_left__await() async {
  p('fixture.dart:18:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxThenE');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

Future<void> flow_left__then() async {
  p('fixture.dart:31:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxListenE');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:45:14 flow_left__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:56:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:67:14 ctxAwaitC');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:74:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:80:14 ctxThenC');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:87:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:94:14 ctxListenC');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:101:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:112:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:123:14 ctxAwaitSE');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

Future<void> flow_left_string__await() async {
  p('fixture.dart:130:14 flow_left_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:136:14 ctxThenSE');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

Future<void> flow_left_string__then() async {
  p('fixture.dart:143:14 flow_left_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:150:14 ctxListenSE');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

Future<void> flow_left_string__listen() async {
  p('fixture.dart:157:14 flow_left_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_left_string__awaitfor() async {
  p('fixture.dart:168:14 flow_left_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:179:14 ctxAwaitSC');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:186:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:192:14 ctxThenSC');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:199:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:206:14 ctxListenSC');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:213:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:224:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_left_string__await': flow_left_string__await, 'flow_left_string__then': flow_left_string__then, 'flow_left_string__listen': flow_left_string__listen, 'flow_left_string__awaitfor': flow_left_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
