import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_elem__await() async {
  p('fixture.dart:21:14 flow_for_in_elem__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:27:14 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_elem__then() async {
  p('fixture.dart:37:14 flow_for_in_elem__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_elem__listen() async {
  p('fixture.dart:54:14 flow_for_in_elem__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_for_in_elem__awaitfor() async {
  p('fixture.dart:65:14 flow_for_in_elem__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:79:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_cond__await() async {
  p('fixture.dart:89:14 flow_for_in_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_cond__then() async {
  p('fixture.dart:105:14 flow_for_in_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:112:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> flow_for_in_cond__listen() async {
  p('fixture.dart:122:14 flow_for_in_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_for_in_cond__awaitfor() async {
  p('fixture.dart:133:14 flow_for_in_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:147:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:157:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:163:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:173:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:180:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:190:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:201:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    sink(l.last);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> flow_for_in_elem_string__await() async {
  p('fixture.dart:225:14 flow_for_in_elem_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> flow_for_in_elem_string__then() async {
  p('fixture.dart:241:14 flow_for_in_elem_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:248:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> flow_for_in_elem_string__listen() async {
  p('fixture.dart:258:14 flow_for_in_elem_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_for_in_elem_string__awaitfor() async {
  p('fixture.dart:269:14 flow_for_in_elem_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <String>[];
    final l = ["", for (final x in src) x];
    sinkString(l.last);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:283:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:293:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:299:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:309:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:316:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:326:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:337:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final src = c >= 0 && d() ? [a] : <String>[];
    final l = ["", for (final x in src) x];
    sinkString(l.last);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem__await': flow_for_in_elem__await, 'flow_for_in_elem__then': flow_for_in_elem__then, 'flow_for_in_elem__listen': flow_for_in_elem__listen, 'flow_for_in_elem__awaitfor': flow_for_in_elem__awaitfor, 'flow_for_in_cond__await': flow_for_in_cond__await, 'flow_for_in_cond__then': flow_for_in_cond__then, 'flow_for_in_cond__listen': flow_for_in_cond__listen, 'flow_for_in_cond__awaitfor': flow_for_in_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_for_in_elem_string__await': flow_for_in_elem_string__await, 'flow_for_in_elem_string__then': flow_for_in_elem_string__then, 'flow_for_in_elem_string__listen': flow_for_in_elem_string__listen, 'flow_for_in_elem_string__awaitfor': flow_for_in_elem_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
