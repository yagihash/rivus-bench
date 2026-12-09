import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__await {
  int pass(int v) {
    p('fixture.dart:12:7 Mtflow_method_arg_result__await.pass');
    return v;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__await() async {
  p('fixture.dart:27:14 flow_method_arg_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Mtflow_method_arg_result__then {
  int pass(int v) {
    p('fixture.dart:34:7 Mtflow_method_arg_result__then.pass');
    return v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__then() async {
  p('fixture.dart:49:14 flow_method_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Mtflow_method_arg_result__listen {
  int pass(int v) {
    p('fixture.dart:57:7 Mtflow_method_arg_result__listen.pass');
    return v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__listen() async {
  p('fixture.dart:72:14 flow_method_arg_result__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Mtflow_method_arg_result__awaitfor {
  int pass(int v) {
    p('fixture.dart:84:7 Mtflow_method_arg_result__awaitfor.pass');
    return v;
  }
}

Future<void> flow_method_arg_result__awaitfor() async {
  p('fixture.dart:90:14 flow_method_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Mtctrl_1__await {
  int pass(int v) {
    p('fixture.dart:104:7 Mtctrl_1__await.pass');
    return v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:110:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:119:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Mtctrl_1__then {
  int pass(int v) {
    p('fixture.dart:126:7 Mtctrl_1__then.pass');
    return v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:132:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:141:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Mtctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:149:7 Mtctrl_1__listen.pass');
    return v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__listen();
  final r = o.pass(a);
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

class Mtctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:176:7 Mtctrl_1__awaitfor.pass');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:182:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Mtflow_method_arg_result_string__await {
  String pass(String v) {
    p('fixture.dart:196:10 Mtflow_method_arg_result_string__await.pass');
    return v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:202:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__await() async {
  p('fixture.dart:211:14 flow_method_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Mtflow_method_arg_result_string__then {
  String pass(String v) {
    p('fixture.dart:218:10 Mtflow_method_arg_result_string__then.pass');
    return v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:224:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__then() async {
  p('fixture.dart:233:14 flow_method_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Mtflow_method_arg_result_string__listen {
  String pass(String v) {
    p('fixture.dart:241:10 Mtflow_method_arg_result_string__listen.pass');
    return v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:247:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__listen() async {
  p('fixture.dart:256:14 flow_method_arg_result_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Mtflow_method_arg_result_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:268:10 Mtflow_method_arg_result_string__awaitfor.pass');
    return v;
  }
}

Future<void> flow_method_arg_result_string__awaitfor() async {
  p('fixture.dart:274:14 flow_method_arg_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Mtflow_method_arg_result_string__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

class Mtctrl_2__await {
  String pass(String v) {
    p('fixture.dart:288:10 Mtctrl_2__await.pass');
    return v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:294:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:303:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Mtctrl_2__then {
  String pass(String v) {
    p('fixture.dart:310:10 Mtctrl_2__then.pass');
    return v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:316:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:325:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Mtctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:333:10 Mtctrl_2__listen.pass');
    return v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:339:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__listen();
  final r = o.pass(a);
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

class Mtctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:360:10 Mtctrl_2__awaitfor.pass');
    return v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:366:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Mtctrl_2__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__await': flow_method_arg_result__await, 'flow_method_arg_result__then': flow_method_arg_result__then, 'flow_method_arg_result__listen': flow_method_arg_result__listen, 'flow_method_arg_result__awaitfor': flow_method_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_method_arg_result_string__await': flow_method_arg_result_string__await, 'flow_method_arg_result_string__then': flow_method_arg_result_string__then, 'flow_method_arg_result_string__listen': flow_method_arg_result_string__listen, 'flow_method_arg_result_string__awaitfor': flow_method_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
