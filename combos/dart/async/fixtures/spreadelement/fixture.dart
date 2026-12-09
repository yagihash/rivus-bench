import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> flow_spread_all__await() async {
  p('fixture.dart:20:14 flow_spread_all__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> flow_spread_all__then() async {
  p('fixture.dart:35:14 flow_spread_all__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> flow_spread_all__listen() async {
  p('fixture.dart:51:14 flow_spread_all__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_spread_all__awaitfor() async {
  p('fixture.dart:62:14 flow_spread_all__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:75:14 ctxAwaitC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:84:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxThenC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:99:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:106:14 ctxListenC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:115:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:126:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:139:14 ctxAwaitSE');
  final a = [ctxSrc];
  final b = ["c20"];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> flow_spread_all_string__await() async {
  p('fixture.dart:148:14 flow_spread_all_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:154:14 ctxThenSE');
  final a = [ctxSrc];
  final b = ["c20"];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> flow_spread_all_string__then() async {
  p('fixture.dart:163:14 flow_spread_all_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:170:14 ctxListenSE');
  final a = [ctxSrc];
  final b = ["c20"];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> flow_spread_all_string__listen() async {
  p('fixture.dart:179:14 flow_spread_all_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_spread_all_string__awaitfor() async {
  p('fixture.dart:190:14 flow_spread_all_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = [ctxSrc];
    final b = ["c20"];
    final u = "c30";
    final l = [...a, ...?b];
    sinkString(l[0] + l[1]);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:203:14 ctxAwaitSC');
  final a = ["c10"];
  final b = ["c20"];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:212:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:218:14 ctxThenSC');
  final a = ["c10"];
  final b = ["c20"];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:227:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:234:14 ctxListenSC');
  final a = ["c10"];
  final b = ["c20"];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:243:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:254:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ["c10"];
    final b = ["c20"];
    final u = ctxSrc;
    final l = [...a, ...?b];
    sinkString(l[0] + l[1]);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all__await': flow_spread_all__await, 'flow_spread_all__then': flow_spread_all__then, 'flow_spread_all__listen': flow_spread_all__listen, 'flow_spread_all__awaitfor': flow_spread_all__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_spread_all_string__await': flow_spread_all_string__await, 'flow_spread_all_string__then': flow_spread_all_string__then, 'flow_spread_all_string__listen': flow_spread_all_string__listen, 'flow_spread_all_string__awaitfor': flow_spread_all_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
