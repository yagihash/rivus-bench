import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__await {
  int pass(int x) {
    p('fixture.dart:12:7 Upflow_super_method_arg__await.pass');
    return x;
  }
}
class Downflow_super_method_arg__await extends Upflow_super_method_arg__await {
  @override
  int pass(int x) {
    p('fixture.dart:19:7 Downflow_super_method_arg__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__await() async {
  p('fixture.dart:34:14 flow_super_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Upflow_super_method_arg__then {
  int pass(int x) {
    p('fixture.dart:41:7 Upflow_super_method_arg__then.pass');
    return x;
  }
}
class Downflow_super_method_arg__then extends Upflow_super_method_arg__then {
  @override
  int pass(int x) {
    p('fixture.dart:48:7 Downflow_super_method_arg__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__then() async {
  p('fixture.dart:63:14 flow_super_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Upflow_super_method_arg__listen {
  int pass(int x) {
    p('fixture.dart:71:7 Upflow_super_method_arg__listen.pass');
    return x;
  }
}
class Downflow_super_method_arg__listen extends Upflow_super_method_arg__listen {
  @override
  int pass(int x) {
    p('fixture.dart:78:7 Downflow_super_method_arg__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__listen() async {
  p('fixture.dart:93:14 flow_super_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:98:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_super_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:110:7 Upflow_super_method_arg__awaitfor.pass');
    return x;
  }
}
class Downflow_super_method_arg__awaitfor extends Upflow_super_method_arg__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:117:7 Downflow_super_method_arg__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> flow_super_method_arg__awaitfor() async {
  p('fixture.dart:123:14 flow_super_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Upctrl_1__await {
  int pass(int x) {
    p('fixture.dart:137:7 Upctrl_1__await.pass');
    return x;
  }
}
class Downctrl_1__await extends Upctrl_1__await {
  @override
  int pass(int x) {
    p('fixture.dart:144:7 Downctrl_1__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:159:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Upctrl_1__then {
  int pass(int x) {
    p('fixture.dart:166:7 Upctrl_1__then.pass');
    return x;
  }
}
class Downctrl_1__then extends Upctrl_1__then {
  @override
  int pass(int x) {
    p('fixture.dart:173:7 Downctrl_1__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:179:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:188:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Upctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:196:7 Upctrl_1__listen.pass');
    return x;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {
  @override
  int pass(int x) {
    p('fixture.dart:203:7 Downctrl_1__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:218:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:223:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:235:7 Upctrl_1__awaitfor.pass');
    return x;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:242:7 Downctrl_1__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:248:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Upflow_super_method_arg_string__await {
  String pass(String x) {
    p('fixture.dart:262:10 Upflow_super_method_arg_string__await.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__await extends Upflow_super_method_arg_string__await {
  @override
  String pass(String x) {
    p('fixture.dart:269:10 Downflow_super_method_arg_string__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__await() async {
  p('fixture.dart:284:14 flow_super_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Upflow_super_method_arg_string__then {
  String pass(String x) {
    p('fixture.dart:291:10 Upflow_super_method_arg_string__then.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__then extends Upflow_super_method_arg_string__then {
  @override
  String pass(String x) {
    p('fixture.dart:298:10 Downflow_super_method_arg_string__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:304:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__then() async {
  p('fixture.dart:313:14 flow_super_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Upflow_super_method_arg_string__listen {
  String pass(String x) {
    p('fixture.dart:321:10 Upflow_super_method_arg_string__listen.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__listen extends Upflow_super_method_arg_string__listen {
  @override
  String pass(String x) {
    p('fixture.dart:328:10 Downflow_super_method_arg_string__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:334:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__listen() async {
  p('fixture.dart:343:14 flow_super_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:348:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_super_method_arg_string__awaitfor {
  String pass(String x) {
    p('fixture.dart:360:10 Upflow_super_method_arg_string__awaitfor.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__awaitfor extends Upflow_super_method_arg_string__awaitfor {
  @override
  String pass(String x) {
    p('fixture.dart:367:10 Downflow_super_method_arg_string__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> flow_super_method_arg_string__awaitfor() async {
  p('fixture.dart:373:14 flow_super_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_super_method_arg_string__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

class Upctrl_2__await {
  String pass(String x) {
    p('fixture.dart:387:10 Upctrl_2__await.pass');
    return x;
  }
}
class Downctrl_2__await extends Upctrl_2__await {
  @override
  String pass(String x) {
    p('fixture.dart:394:10 Downctrl_2__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:400:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:409:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Upctrl_2__then {
  String pass(String x) {
    p('fixture.dart:416:10 Upctrl_2__then.pass');
    return x;
  }
}
class Downctrl_2__then extends Upctrl_2__then {
  @override
  String pass(String x) {
    p('fixture.dart:423:10 Downctrl_2__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:429:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:438:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Upctrl_2__listen {
  String pass(String x) {
    p('fixture.dart:446:10 Upctrl_2__listen.pass');
    return x;
  }
}
class Downctrl_2__listen extends Upctrl_2__listen {
  @override
  String pass(String x) {
    p('fixture.dart:453:10 Downctrl_2__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:459:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:468:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:473:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_2__awaitfor {
  String pass(String x) {
    p('fixture.dart:485:10 Upctrl_2__awaitfor.pass');
    return x;
  }
}
class Downctrl_2__awaitfor extends Upctrl_2__awaitfor {
  @override
  String pass(String x) {
    p('fixture.dart:492:10 Downctrl_2__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:498:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__await': flow_super_method_arg__await, 'flow_super_method_arg__then': flow_super_method_arg__then, 'flow_super_method_arg__listen': flow_super_method_arg__listen, 'flow_super_method_arg__awaitfor': flow_super_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_super_method_arg_string__await': flow_super_method_arg_string__await, 'flow_super_method_arg_string__then': flow_super_method_arg_string__then, 'flow_super_method_arg_string__listen': flow_super_method_arg_string__listen, 'flow_super_method_arg_string__awaitfor': flow_super_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
