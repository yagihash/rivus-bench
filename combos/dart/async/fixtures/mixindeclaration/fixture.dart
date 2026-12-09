import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__await {
  int pass(int x) {
    p('fixture.dart:12:7 Passflow_mixin_method_arg__await.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__await with Passflow_mixin_method_arg__await {}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__await() async {
  p('fixture.dart:28:14 flow_mixin_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

mixin Passflow_mixin_method_arg__then {
  int pass(int x) {
    p('fixture.dart:35:7 Passflow_mixin_method_arg__then.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__then with Passflow_mixin_method_arg__then {}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__then() async {
  p('fixture.dart:51:14 flow_mixin_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

mixin Passflow_mixin_method_arg__listen {
  int pass(int x) {
    p('fixture.dart:59:7 Passflow_mixin_method_arg__listen.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__listen with Passflow_mixin_method_arg__listen {}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__listen() async {
  p('fixture.dart:75:14 flow_mixin_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:80:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passflow_mixin_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:92:7 Passflow_mixin_method_arg__awaitfor.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__awaitfor with Passflow_mixin_method_arg__awaitfor {}

Future<void> flow_mixin_method_arg__awaitfor() async {
  p('fixture.dart:99:14 flow_mixin_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

mixin Passctrl_1__await {
  int pass(int x) {
    p('fixture.dart:113:7 Passctrl_1__await.pass');
    return x;
  }
}
class Hostctrl_1__await with Passctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

mixin Passctrl_1__then {
  int pass(int x) {
    p('fixture.dart:136:7 Passctrl_1__then.pass');
    return x;
  }
}
class Hostctrl_1__then with Passctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:143:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:152:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

mixin Passctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:160:7 Passctrl_1__listen.pass');
    return x;
  }
}
class Hostctrl_1__listen with Passctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:176:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:181:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:193:7 Passctrl_1__awaitfor.pass');
    return x;
  }
}
class Hostctrl_1__awaitfor with Passctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:200:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

mixin Passflow_mixin_method_arg_string__await {
  String pass(String x) {
    p('fixture.dart:214:10 Passflow_mixin_method_arg_string__await.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__await with Passflow_mixin_method_arg_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:221:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__await() async {
  p('fixture.dart:230:14 flow_mixin_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

mixin Passflow_mixin_method_arg_string__then {
  String pass(String x) {
    p('fixture.dart:237:10 Passflow_mixin_method_arg_string__then.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__then with Passflow_mixin_method_arg_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__then() async {
  p('fixture.dart:253:14 flow_mixin_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

mixin Passflow_mixin_method_arg_string__listen {
  String pass(String x) {
    p('fixture.dart:261:10 Passflow_mixin_method_arg_string__listen.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__listen with Passflow_mixin_method_arg_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:268:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__listen() async {
  p('fixture.dart:277:14 flow_mixin_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:282:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passflow_mixin_method_arg_string__awaitfor {
  String pass(String x) {
    p('fixture.dart:294:10 Passflow_mixin_method_arg_string__awaitfor.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__awaitfor with Passflow_mixin_method_arg_string__awaitfor {}

Future<void> flow_mixin_method_arg_string__awaitfor() async {
  p('fixture.dart:301:14 flow_mixin_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = Hostflow_mixin_method_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

mixin Passctrl_2__await {
  String pass(String x) {
    p('fixture.dart:315:10 Passctrl_2__await.pass');
    return x;
  }
}
class Hostctrl_2__await with Passctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:322:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:331:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

mixin Passctrl_2__then {
  String pass(String x) {
    p('fixture.dart:338:10 Passctrl_2__then.pass');
    return x;
  }
}
class Hostctrl_2__then with Passctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:345:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:354:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

mixin Passctrl_2__listen {
  String pass(String x) {
    p('fixture.dart:362:10 Passctrl_2__listen.pass');
    return x;
  }
}
class Hostctrl_2__listen with Passctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:369:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:378:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:383:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_2__awaitfor {
  String pass(String x) {
    p('fixture.dart:395:10 Passctrl_2__awaitfor.pass');
    return x;
  }
}
class Hostctrl_2__awaitfor with Passctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:402:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = Hostctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__await': flow_mixin_method_arg__await, 'flow_mixin_method_arg__then': flow_mixin_method_arg__then, 'flow_mixin_method_arg__listen': flow_mixin_method_arg__listen, 'flow_mixin_method_arg__awaitfor': flow_mixin_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_mixin_method_arg_string__await': flow_mixin_method_arg_string__await, 'flow_mixin_method_arg_string__then': flow_mixin_method_arg_string__then, 'flow_mixin_method_arg_string__listen': flow_mixin_method_arg_string__listen, 'flow_mixin_method_arg_string__awaitfor': flow_mixin_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
