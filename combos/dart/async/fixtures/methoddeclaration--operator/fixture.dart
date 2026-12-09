import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:13:16 Opflow_operator_receiver_field__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__await();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__await() async {
  p('fixture.dart:30:14 flow_operator_receiver_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Opflow_operator_receiver_field__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:38:16 Opflow_operator_receiver_field__then.+');
    return n + o;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__then();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__then() async {
  p('fixture.dart:55:14 flow_operator_receiver_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Opflow_operator_receiver_field__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:64:16 Opflow_operator_receiver_field__listen.+');
    return n + o;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__listen();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> flow_operator_receiver_field__listen() async {
  p('fixture.dart:81:14 flow_operator_receiver_field__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Opflow_operator_receiver_field__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:94:16 Opflow_operator_receiver_field__awaitfor.+');
    return n + o;
  }
}

Future<void> flow_operator_receiver_field__awaitfor() async {
  p('fixture.dart:100:14 flow_operator_receiver_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__awaitfor();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class Opctrl_1__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:117:16 Opctrl_1__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:123:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__await();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Opctrl_1__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:142:16 Opctrl_1__then.+');
    return n + o;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__then();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:159:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Opctrl_1__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:168:16 Opctrl_1__listen.+');
    return n + o;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:174:14 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__listen();
  o.n = a;
  final r = o + b;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Opctrl_1__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:198:16 Opctrl_1__awaitfor.+');
    return n + o;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:204:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__awaitfor();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class Opflow_operator_receiver_field_string__await {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:221:19 Opflow_operator_receiver_field_string__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:227:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__await();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__await() async {
  p('fixture.dart:238:14 flow_operator_receiver_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Opflow_operator_receiver_field_string__then {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:246:19 Opflow_operator_receiver_field_string__then.+');
    return n + o;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:252:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__then();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__then() async {
  p('fixture.dart:263:14 flow_operator_receiver_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Opflow_operator_receiver_field_string__listen {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:272:19 Opflow_operator_receiver_field_string__listen.+');
    return n + o;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:278:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__listen();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> flow_operator_receiver_field_string__listen() async {
  p('fixture.dart:289:14 flow_operator_receiver_field_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Opflow_operator_receiver_field_string__awaitfor {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:302:19 Opflow_operator_receiver_field_string__awaitfor.+');
    return n + o;
  }
}

Future<void> flow_operator_receiver_field_string__awaitfor() async {
  p('fixture.dart:308:14 flow_operator_receiver_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__awaitfor();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

class Opctrl_2__await {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:325:19 Opctrl_2__await.+');
    return n + o;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:331:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__await();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:342:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Opctrl_2__then {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:350:19 Opctrl_2__then.+');
    return n + o;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:356:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__then();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:367:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Opctrl_2__listen {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:376:19 Opctrl_2__listen.+');
    return n + o;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:382:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__listen();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:393:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Opctrl_2__awaitfor {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:406:19 Opctrl_2__awaitfor.+');
    return n + o;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:412:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__awaitfor();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__await': flow_operator_receiver_field__await, 'flow_operator_receiver_field__then': flow_operator_receiver_field__then, 'flow_operator_receiver_field__listen': flow_operator_receiver_field__listen, 'flow_operator_receiver_field__awaitfor': flow_operator_receiver_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_operator_receiver_field_string__await': flow_operator_receiver_field_string__await, 'flow_operator_receiver_field_string__then': flow_operator_receiver_field_string__then, 'flow_operator_receiver_field_string__listen': flow_operator_receiver_field_string__listen, 'flow_operator_receiver_field_string__awaitfor': flow_operator_receiver_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
