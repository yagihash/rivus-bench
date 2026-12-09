import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> flow_joined__await() async {
  p('fixture.dart:21:14 flow_joined__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:27:14 ctxThenI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> flow_joined__then() async {
  p('fixture.dart:37:14 flow_joined__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:44:14 ctxListenI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> flow_joined__listen() async {
  p('fixture.dart:54:14 flow_joined__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_joined__awaitfor() async {
  p('fixture.dart:65:14 flow_joined__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:79:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:89:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:105:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:112:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:122:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:133:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:147:14 ctxAwaitSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> flow_joined_string__await() async {
  p('fixture.dart:157:14 flow_joined_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:163:14 ctxThenSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> flow_joined_string__then() async {
  p('fixture.dart:173:14 flow_joined_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:180:14 ctxListenSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> flow_joined_string__listen() async {
  p('fixture.dart:190:14 flow_joined_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_joined_string__awaitfor() async {
  p('fixture.dart:201:14 flow_joined_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:215:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:225:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:231:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:241:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:248:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:258:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:269:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__await': flow_joined__await, 'flow_joined__then': flow_joined__then, 'flow_joined__listen': flow_joined__listen, 'flow_joined__awaitfor': flow_joined__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_joined_string__await': flow_joined_string__await, 'flow_joined_string__then': flow_joined_string__then, 'flow_joined_string__listen': flow_joined_string__listen, 'flow_joined_string__awaitfor': flow_joined_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
