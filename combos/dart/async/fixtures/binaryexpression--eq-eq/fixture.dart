import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__await(int v) {
  p('fixture.dart:11:5 kflow_left__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__await(l0);
  final rr = kflow_left__await(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__await() async {
  p('fixture.dart:29:14 flow_left__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int kflow_left__then(int v) {
  p('fixture.dart:35:5 kflow_left__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:42:14 ctxThenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__then(l0);
  final rr = kflow_left__then(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__then() async {
  p('fixture.dart:53:14 flow_left__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int kflow_left__listen(int v) {
  p('fixture.dart:60:5 kflow_left__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:67:14 ctxListenI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__listen(l0);
  final rr = kflow_left__listen(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left__listen() async {
  p('fixture.dart:78:14 flow_left__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int kflow_left__awaitfor(int v) {
  p('fixture.dart:89:5 kflow_left__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> flow_left__awaitfor() async {
  p('fixture.dart:96:14 flow_left__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__awaitfor(l0);
    final rr = kflow_left__awaitfor(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

int kctrl_1__await(int v) {
  p('fixture.dart:111:5 kctrl_1__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:118:14 ctxAwaitC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__await(l0);
  final rr = kctrl_1__await(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int kctrl_1__then(int v) {
  p('fixture.dart:135:5 kctrl_1__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:142:14 ctxThenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__then(l0);
  final rr = kctrl_1__then(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:153:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int kctrl_1__listen(int v) {
  p('fixture.dart:160:5 kctrl_1__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxListenC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__listen(l0);
  final rr = kctrl_1__listen(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:178:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int kctrl_1__awaitfor(int v) {
  p('fixture.dart:189:5 kctrl_1__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:196:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__awaitfor(l0);
    final rr = kctrl_1__awaitfor(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

String kflow_left_string__await(String v) {
  p('fixture.dart:211:8 kflow_left_string__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:218:14 ctxAwaitSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__await(l0);
  final rr = kflow_left_string__await(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__await() async {
  p('fixture.dart:229:14 flow_left_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

String kflow_left_string__then(String v) {
  p('fixture.dart:235:8 kflow_left_string__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:242:14 ctxThenSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__then(l0);
  final rr = kflow_left_string__then(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__then() async {
  p('fixture.dart:253:14 flow_left_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

String kflow_left_string__listen(String v) {
  p('fixture.dart:260:8 kflow_left_string__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:267:14 ctxListenSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__listen(l0);
  final rr = kflow_left_string__listen(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> flow_left_string__listen() async {
  p('fixture.dart:278:14 flow_left_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String kflow_left_string__awaitfor(String v) {
  p('fixture.dart:289:8 kflow_left_string__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> flow_left_string__awaitfor() async {
  p('fixture.dart:296:14 flow_left_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__awaitfor(l0);
    final rr = kflow_left_string__awaitfor(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

String kctrl_2__await(String v) {
  p('fixture.dart:311:8 kctrl_2__await');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:318:14 ctxAwaitSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__await(l0);
  final rr = kctrl_2__await(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:329:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String kctrl_2__then(String v) {
  p('fixture.dart:335:8 kctrl_2__then');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:342:14 ctxThenSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__then(l0);
  final rr = kctrl_2__then(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:353:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String kctrl_2__listen(String v) {
  p('fixture.dart:360:8 kctrl_2__listen');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:367:14 ctxListenSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__listen(l0);
  final rr = kctrl_2__listen(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:378:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String kctrl_2__awaitfor(String v) {
  p('fixture.dart:389:8 kctrl_2__awaitfor');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:396:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__awaitfor(l0);
    final rr = kctrl_2__awaitfor(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__await': flow_left__await, 'flow_left__then': flow_left__then, 'flow_left__listen': flow_left__listen, 'flow_left__awaitfor': flow_left__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_left_string__await': flow_left_string__await, 'flow_left_string__then': flow_left_string__then, 'flow_left_string__listen': flow_left_string__listen, 'flow_left_string__awaitfor': flow_left_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
