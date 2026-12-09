import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:11:3 sameg');
  return v;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> flow_ref_call__await() async {
  p('fixture.dart:25:14 flow_ref_call__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:31:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> flow_ref_call__then() async {
  p('fixture.dart:40:14 flow_ref_call__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> flow_ref_call__listen() async {
  p('fixture.dart:56:14 flow_ref_call__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_ref_call__awaitfor() async {
  p('fixture.dart:67:14 flow_ref_call__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:80:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:89:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:104:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:111:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:120:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:131:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:144:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_ref_call_string__await() async {
  p('fixture.dart:153:14 flow_ref_call_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:159:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_ref_call_string__then() async {
  p('fixture.dart:168:14 flow_ref_call_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:175:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_ref_call_string__listen() async {
  p('fixture.dart:184:14 flow_ref_call_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_ref_call_string__awaitfor() async {
  p('fixture.dart:195:14 flow_ref_call_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:208:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:217:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:223:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:232:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:239:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:248:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:259:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__await': flow_ref_call__await, 'flow_ref_call__then': flow_ref_call__then, 'flow_ref_call__listen': flow_ref_call__listen, 'flow_ref_call__awaitfor': flow_ref_call__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_ref_call_string__await': flow_ref_call_string__await, 'flow_ref_call_string__then': flow_ref_call_string__then, 'flow_ref_call_string__listen': flow_ref_call_string__listen, 'flow_ref_call_string__awaitfor': flow_ref_call_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
