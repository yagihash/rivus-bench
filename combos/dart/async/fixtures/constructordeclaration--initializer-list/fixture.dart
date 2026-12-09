import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field__await {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__await(int v) : a = v, b = 0;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__await(a).a;
  sink(r);
}

Future<void> flow_init_list_arg_field__await() async {
  p('fixture.dart:25:14 flow_init_list_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Ilflow_init_list_arg_field__then {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__then(int v) : a = v, b = 0;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__then(a).a;
  sink(r);
}

Future<void> flow_init_list_arg_field__then() async {
  p('fixture.dart:45:14 flow_init_list_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Ilflow_init_list_arg_field__listen {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__listen(int v) : a = v, b = 0;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__listen(a).a;
  sink(r);
}

Future<void> flow_init_list_arg_field__listen() async {
  p('fixture.dart:66:14 flow_init_list_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:71:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Ilflow_init_list_arg_field__awaitfor {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__awaitfor(int v) : a = v, b = 0;
}

Future<void> flow_init_list_arg_field__awaitfor() async {
  p('fixture.dart:88:14 flow_init_list_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__awaitfor(a).a;
    sink(r);
  }
}

class Ilctrl_1__await {
  final int a;
  final int b;
  Ilctrl_1__await(int v) : a = v, b = 0;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:106:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__await(a).a;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:114:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Ilctrl_1__then {
  final int a;
  final int b;
  Ilctrl_1__then(int v) : a = v, b = 0;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__then(a).a;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:134:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Ilctrl_1__listen {
  final int a;
  final int b;
  Ilctrl_1__listen(int v) : a = v, b = 0;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:147:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__listen(a).a;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:155:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:160:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Ilctrl_1__awaitfor {
  final int a;
  final int b;
  Ilctrl_1__awaitfor(int v) : a = v, b = 0;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:177:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__awaitfor(a).a;
    sink(r);
  }
}

class Ilflow_init_list_arg_field_string__await {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__await(String v) : a = v, b = "";
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:195:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__await(a).a;
  sinkString(r);
}

Future<void> flow_init_list_arg_field_string__await() async {
  p('fixture.dart:203:14 flow_init_list_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Ilflow_init_list_arg_field_string__then {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__then(String v) : a = v, b = "";
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__then(a).a;
  sinkString(r);
}

Future<void> flow_init_list_arg_field_string__then() async {
  p('fixture.dart:223:14 flow_init_list_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Ilflow_init_list_arg_field_string__listen {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__listen(String v) : a = v, b = "";
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:236:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__listen(a).a;
  sinkString(r);
}

Future<void> flow_init_list_arg_field_string__listen() async {
  p('fixture.dart:244:14 flow_init_list_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:249:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Ilflow_init_list_arg_field_string__awaitfor {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__awaitfor(String v) : a = v, b = "";
}

Future<void> flow_init_list_arg_field_string__awaitfor() async {
  p('fixture.dart:266:14 flow_init_list_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Ilflow_init_list_arg_field_string__awaitfor(a).a;
    sinkString(r);
  }
}

class Ilctrl_2__await {
  final String a;
  final String b;
  Ilctrl_2__await(String v) : a = v, b = "";
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:284:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__await(a).a;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:292:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Ilctrl_2__then {
  final String a;
  final String b;
  Ilctrl_2__then(String v) : a = v, b = "";
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:304:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__then(a).a;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:312:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Ilctrl_2__listen {
  final String a;
  final String b;
  Ilctrl_2__listen(String v) : a = v, b = "";
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:325:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__listen(a).a;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:333:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:338:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Ilctrl_2__awaitfor {
  final String a;
  final String b;
  Ilctrl_2__awaitfor(String v) : a = v, b = "";
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:355:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Ilctrl_2__awaitfor(a).a;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__await': flow_init_list_arg_field__await, 'flow_init_list_arg_field__then': flow_init_list_arg_field__then, 'flow_init_list_arg_field__listen': flow_init_list_arg_field__listen, 'flow_init_list_arg_field__awaitfor': flow_init_list_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_init_list_arg_field_string__await': flow_init_list_arg_field_string__await, 'flow_init_list_arg_field_string__then': flow_init_list_arg_field_string__then, 'flow_init_list_arg_field_string__listen': flow_init_list_arg_field_string__listen, 'flow_init_list_arg_field_string__awaitfor': flow_init_list_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
