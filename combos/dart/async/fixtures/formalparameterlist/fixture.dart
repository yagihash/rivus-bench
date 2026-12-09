import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__await(int x, {int q = -5}) {
  p('fixture.dart:11:5 mixflow_list_positional__await');
  return x + q;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__await(a, q: b);
  sink(r);
}

Future<void> flow_list_positional__await() async {
  p('fixture.dart:25:14 flow_list_positional__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int mixflow_list_positional__then(int x, {int q = -5}) {
  p('fixture.dart:31:5 mixflow_list_positional__then');
  return x + q;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__then(a, q: b);
  sink(r);
}

Future<void> flow_list_positional__then() async {
  p('fixture.dart:45:14 flow_list_positional__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int mixflow_list_positional__listen(int x, {int q = -5}) {
  p('fixture.dart:52:5 mixflow_list_positional__listen');
  return x + q;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__listen(a, q: b);
  sink(r);
}

Future<void> flow_list_positional__listen() async {
  p('fixture.dart:66:14 flow_list_positional__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int mixflow_list_positional__awaitfor(int x, {int q = -5}) {
  p('fixture.dart:77:5 mixflow_list_positional__awaitfor');
  return x + q;
}

Future<void> flow_list_positional__awaitfor() async {
  p('fixture.dart:82:14 flow_list_positional__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__awaitfor(a, q: b);
    sink(r);
  }
}

int mixctrl_1__await(int x, {int q = -5}) {
  p('fixture.dart:95:5 mixctrl_1__await');
  return x + q;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__await(a, q: b);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int mixctrl_1__then(int x, {int q = -5}) {
  p('fixture.dart:115:5 mixctrl_1__then');
  return x + q;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__then(a, q: b);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:129:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int mixctrl_1__listen(int x, {int q = -5}) {
  p('fixture.dart:136:5 mixctrl_1__listen');
  return x + q;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:141:14 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__listen(a, q: b);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:150:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int mixctrl_1__awaitfor(int x, {int q = -5}) {
  p('fixture.dart:161:5 mixctrl_1__awaitfor');
  return x + q;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:166:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__awaitfor(a, q: b);
    sink(r);
  }
}

String mixflow_list_positional_string__await(String x, {String q = "mark"}) {
  p('fixture.dart:179:8 mixflow_list_positional_string__await');
  return x + q;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:184:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__await(a, q: b);
  sinkString(r);
}

Future<void> flow_list_positional_string__await() async {
  p('fixture.dart:193:14 flow_list_positional_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String mixflow_list_positional_string__then(String x, {String q = "mark"}) {
  p('fixture.dart:199:8 mixflow_list_positional_string__then');
  return x + q;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:204:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__then(a, q: b);
  sinkString(r);
}

Future<void> flow_list_positional_string__then() async {
  p('fixture.dart:213:14 flow_list_positional_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String mixflow_list_positional_string__listen(String x, {String q = "mark"}) {
  p('fixture.dart:220:8 mixflow_list_positional_string__listen');
  return x + q;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__listen(a, q: b);
  sinkString(r);
}

Future<void> flow_list_positional_string__listen() async {
  p('fixture.dart:234:14 flow_list_positional_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String mixflow_list_positional_string__awaitfor(String x, {String q = "mark"}) {
  p('fixture.dart:245:8 mixflow_list_positional_string__awaitfor');
  return x + q;
}

Future<void> flow_list_positional_string__awaitfor() async {
  p('fixture.dart:250:14 flow_list_positional_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r = mixflow_list_positional_string__awaitfor(a, q: b);
    sinkString(r);
  }
}

String mixctrl_2__await(String x, {String q = "mark"}) {
  p('fixture.dart:263:8 mixctrl_2__await');
  return x + q;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:268:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__await(a, q: b);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:277:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String mixctrl_2__then(String x, {String q = "mark"}) {
  p('fixture.dart:283:8 mixctrl_2__then');
  return x + q;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:288:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__then(a, q: b);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:297:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String mixctrl_2__listen(String x, {String q = "mark"}) {
  p('fixture.dart:304:8 mixctrl_2__listen');
  return x + q;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__listen(a, q: b);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:318:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String mixctrl_2__awaitfor(String x, {String q = "mark"}) {
  p('fixture.dart:329:8 mixctrl_2__awaitfor');
  return x + q;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:334:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r = mixctrl_2__awaitfor(a, q: b);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__await': flow_list_positional__await, 'flow_list_positional__then': flow_list_positional__then, 'flow_list_positional__listen': flow_list_positional__listen, 'flow_list_positional__awaitfor': flow_list_positional__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_list_positional_string__await': flow_list_positional_string__await, 'flow_list_positional_string__then': flow_list_positional_string__then, 'flow_list_positional_string__listen': flow_list_positional_string__listen, 'flow_list_positional_string__awaitfor': flow_list_positional_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
