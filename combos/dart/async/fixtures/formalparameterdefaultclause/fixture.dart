import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__await(int x, [int y = -5]) {
  p('fixture.dart:11:5 growflow_default_kept_arg__await');
  return x + y;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__await(a);
  final r2 = growflow_default_kept_arg__await(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> flow_default_kept_arg__await() async {
  p('fixture.dart:27:14 flow_default_kept_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int growflow_default_kept_arg__then(int x, [int y = -5]) {
  p('fixture.dart:33:5 growflow_default_kept_arg__then');
  return x + y;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__then(a);
  final r2 = growflow_default_kept_arg__then(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> flow_default_kept_arg__then() async {
  p('fixture.dart:49:14 flow_default_kept_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int growflow_default_kept_arg__listen(int x, [int y = -5]) {
  p('fixture.dart:56:5 growflow_default_kept_arg__listen');
  return x + y;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__listen(a);
  final r2 = growflow_default_kept_arg__listen(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> flow_default_kept_arg__listen() async {
  p('fixture.dart:72:14 flow_default_kept_arg__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int growflow_default_kept_arg__awaitfor(int x, [int y = -5]) {
  p('fixture.dart:83:5 growflow_default_kept_arg__awaitfor');
  return x + y;
}

Future<void> flow_default_kept_arg__awaitfor() async {
  p('fixture.dart:88:14 flow_default_kept_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__awaitfor(a);
    final r2 = growflow_default_kept_arg__awaitfor(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

int growctrl_1__await(int x, [int y = -5]) {
  p('fixture.dart:103:5 growctrl_1__await');
  return x + y;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__await(a);
  final r2 = growctrl_1__await(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:119:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int growctrl_1__then(int x, [int y = -5]) {
  p('fixture.dart:125:5 growctrl_1__then');
  return x + y;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__then(a);
  final r2 = growctrl_1__then(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:141:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int growctrl_1__listen(int x, [int y = -5]) {
  p('fixture.dart:148:5 growctrl_1__listen');
  return x + y;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__listen(a);
  final r2 = growctrl_1__listen(-5, b);
  final r = r1 + r2;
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

int growctrl_1__awaitfor(int x, [int y = -5]) {
  p('fixture.dart:175:5 growctrl_1__awaitfor');
  return x + y;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:180:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__awaitfor(a);
    final r2 = growctrl_1__awaitfor(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

String growflow_default_kept_arg_string__await(String x, [String y = "mark"]) {
  p('fixture.dart:195:8 growflow_default_kept_arg_string__await');
  return x + y;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__await(a);
  final r2 = growflow_default_kept_arg_string__await("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> flow_default_kept_arg_string__await() async {
  p('fixture.dart:211:14 flow_default_kept_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String growflow_default_kept_arg_string__then(String x, [String y = "mark"]) {
  p('fixture.dart:217:8 growflow_default_kept_arg_string__then');
  return x + y;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:222:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__then(a);
  final r2 = growflow_default_kept_arg_string__then("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> flow_default_kept_arg_string__then() async {
  p('fixture.dart:233:14 flow_default_kept_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String growflow_default_kept_arg_string__listen(String x, [String y = "mark"]) {
  p('fixture.dart:240:8 growflow_default_kept_arg_string__listen');
  return x + y;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:245:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__listen(a);
  final r2 = growflow_default_kept_arg_string__listen("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> flow_default_kept_arg_string__listen() async {
  p('fixture.dart:256:14 flow_default_kept_arg_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String growflow_default_kept_arg_string__awaitfor(String x, [String y = "mark"]) {
  p('fixture.dart:267:8 growflow_default_kept_arg_string__awaitfor');
  return x + y;
}

Future<void> flow_default_kept_arg_string__awaitfor() async {
  p('fixture.dart:272:14 flow_default_kept_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r1 = growflow_default_kept_arg_string__awaitfor(a);
    final r2 = growflow_default_kept_arg_string__awaitfor("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

String growctrl_2__await(String x, [String y = "mark"]) {
  p('fixture.dart:287:8 growctrl_2__await');
  return x + y;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:292:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__await(a);
  final r2 = growctrl_2__await("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:303:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String growctrl_2__then(String x, [String y = "mark"]) {
  p('fixture.dart:309:8 growctrl_2__then');
  return x + y;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:314:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__then(a);
  final r2 = growctrl_2__then("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:325:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String growctrl_2__listen(String x, [String y = "mark"]) {
  p('fixture.dart:332:8 growctrl_2__listen');
  return x + y;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:337:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__listen(a);
  final r2 = growctrl_2__listen("mark", b);
  final r = r1 + r2;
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

String growctrl_2__awaitfor(String x, [String y = "mark"]) {
  p('fixture.dart:359:8 growctrl_2__awaitfor');
  return x + y;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:364:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r1 = growctrl_2__awaitfor(a);
    final r2 = growctrl_2__awaitfor("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__await': flow_default_kept_arg__await, 'flow_default_kept_arg__then': flow_default_kept_arg__then, 'flow_default_kept_arg__listen': flow_default_kept_arg__listen, 'flow_default_kept_arg__awaitfor': flow_default_kept_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_default_kept_arg_string__await': flow_default_kept_arg_string__await, 'flow_default_kept_arg_string__then': flow_default_kept_arg_string__then, 'flow_default_kept_arg_string__listen': flow_default_kept_arg_string__listen, 'flow_default_kept_arg_string__awaitfor': flow_default_kept_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
