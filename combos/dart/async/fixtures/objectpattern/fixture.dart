import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

Future<void> flow_objpat_getter__await() async {
  p('fixture.dart:20:14 flow_objpat_getter__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:26:14 ctxThenI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

Future<void> flow_objpat_getter__then() async {
  p('fixture.dart:35:14 flow_objpat_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:42:14 ctxListenI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

Future<void> flow_objpat_getter__listen() async {
  p('fixture.dart:51:14 flow_objpat_getter__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_objpat_getter__awaitfor() async {
  p('fixture.dart:62:14 flow_objpat_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:75:14 ctxAwaitC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:84:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:90:14 ctxThenC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:99:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:106:14 ctxListenC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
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
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:139:14 ctxAwaitSI');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

Future<void> flow_objpat_getter_string__await() async {
  p('fixture.dart:148:14 flow_objpat_getter_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:154:14 ctxThenSI');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

Future<void> flow_objpat_getter_string__then() async {
  p('fixture.dart:163:14 flow_objpat_getter_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:170:14 ctxListenSI');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

Future<void> flow_objpat_getter_string__listen() async {
  p('fixture.dart:179:14 flow_objpat_getter_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_objpat_getter_string__awaitfor() async {
  p('fixture.dart:190:14 flow_objpat_getter_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final l = ["c10", ctxSrc];
    final u = "c30";
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:203:14 ctxAwaitSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:212:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:218:14 ctxThenSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:227:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:234:14 ctxListenSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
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
    final l = ["c10", "c20"];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter__await': flow_objpat_getter__await, 'flow_objpat_getter__then': flow_objpat_getter__then, 'flow_objpat_getter__listen': flow_objpat_getter__listen, 'flow_objpat_getter__awaitfor': flow_objpat_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_objpat_getter_string__await': flow_objpat_getter_string__await, 'flow_objpat_getter_string__then': flow_objpat_getter_string__then, 'flow_objpat_getter_string__listen': flow_objpat_getter_string__listen, 'flow_objpat_getter_string__awaitfor': flow_objpat_getter_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
