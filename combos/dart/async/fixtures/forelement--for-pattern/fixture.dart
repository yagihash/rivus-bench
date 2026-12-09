import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__await() async {
  p('fixture.dart:19:14 flow_for_pattern_bind__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__then() async {
  p('fixture.dart:33:14 flow_for_pattern_bind__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> flow_for_pattern_bind__listen() async {
  p('fixture.dart:48:14 flow_for_pattern_bind__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_for_pattern_bind__awaitfor() async {
  p('fixture.dart:59:14 flow_for_pattern_bind__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:71:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:79:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:85:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:93:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:108:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:119:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:131:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__await() async {
  p('fixture.dart:139:14 flow_for_pattern_bind_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:145:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__then() async {
  p('fixture.dart:153:14 flow_for_pattern_bind_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:160:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> flow_for_pattern_bind_string__listen() async {
  p('fixture.dart:168:14 flow_for_pattern_bind_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_for_pattern_bind_string__awaitfor() async {
  p('fixture.dart:179:14 flow_for_pattern_bind_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sinkString(l[0]);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:191:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:199:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:205:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:213:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:220:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sinkString(l[0]);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:228:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:239:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sinkString(l[0]);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_pattern_bind__await': flow_for_pattern_bind__await, 'flow_for_pattern_bind__then': flow_for_pattern_bind__then, 'flow_for_pattern_bind__listen': flow_for_pattern_bind__listen, 'flow_for_pattern_bind__awaitfor': flow_for_pattern_bind__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_for_pattern_bind_string__await': flow_for_pattern_bind_string__await, 'flow_for_pattern_bind_string__then': flow_for_pattern_bind_string__then, 'flow_for_pattern_bind_string__listen': flow_for_pattern_bind_string__listen, 'flow_for_pattern_bind_string__awaitfor': flow_for_pattern_bind_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
