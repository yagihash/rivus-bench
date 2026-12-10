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

class Upflow_super_method_arg__listen_async {
  int pass(int x) {
    p('fixture.dart:110:7 Upflow_super_method_arg__listen_async.pass');
    return x;
  }
}
class Downflow_super_method_arg__listen_async extends Upflow_super_method_arg__listen_async {
  @override
  int pass(int x) {
    p('fixture.dart:117:7 Downflow_super_method_arg__listen_async.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:123:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__listen_async();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_super_method_arg__listen_async() async {
  p('fixture.dart:132:14 flow_super_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:137:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_super_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:149:7 Upflow_super_method_arg__awaitfor.pass');
    return x;
  }
}
class Downflow_super_method_arg__awaitfor extends Upflow_super_method_arg__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:156:7 Downflow_super_method_arg__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> flow_super_method_arg__awaitfor() async {
  p('fixture.dart:162:14 flow_super_method_arg__awaitfor');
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
    p('fixture.dart:176:7 Upctrl_1__await.pass');
    return x;
  }
}
class Downctrl_1__await extends Upctrl_1__await {
  @override
  int pass(int x) {
    p('fixture.dart:183:7 Downctrl_1__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Upctrl_1__then {
  int pass(int x) {
    p('fixture.dart:205:7 Upctrl_1__then.pass');
    return x;
  }
}
class Downctrl_1__then extends Upctrl_1__then {
  @override
  int pass(int x) {
    p('fixture.dart:212:7 Downctrl_1__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:218:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Upctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:235:7 Upctrl_1__listen.pass');
    return x;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {
  @override
  int pass(int x) {
    p('fixture.dart:242:7 Downctrl_1__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:248:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_1__listen_async {
  int pass(int x) {
    p('fixture.dart:274:7 Upctrl_1__listen_async.pass');
    return x;
  }
}
class Downctrl_1__listen_async extends Upctrl_1__listen_async {
  @override
  int pass(int x) {
    p('fixture.dart:281:7 Downctrl_1__listen_async.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:287:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen_async();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:313:7 Upctrl_1__awaitfor.pass');
    return x;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:320:7 Downctrl_1__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:326:14 ctrl_1__awaitfor');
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
    p('fixture.dart:340:10 Upflow_super_method_arg_string__await.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__await extends Upflow_super_method_arg_string__await {
  @override
  String pass(String x) {
    p('fixture.dart:347:10 Downflow_super_method_arg_string__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:353:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__await() async {
  p('fixture.dart:362:14 flow_super_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Upflow_super_method_arg_string__then {
  String pass(String x) {
    p('fixture.dart:369:10 Upflow_super_method_arg_string__then.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__then extends Upflow_super_method_arg_string__then {
  @override
  String pass(String x) {
    p('fixture.dart:376:10 Downflow_super_method_arg_string__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__then() async {
  p('fixture.dart:391:14 flow_super_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Upflow_super_method_arg_string__listen {
  String pass(String x) {
    p('fixture.dart:399:10 Upflow_super_method_arg_string__listen.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__listen extends Upflow_super_method_arg_string__listen {
  @override
  String pass(String x) {
    p('fixture.dart:406:10 Downflow_super_method_arg_string__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:412:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__listen() async {
  p('fixture.dart:421:14 flow_super_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:426:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_super_method_arg_string__listen_async {
  String pass(String x) {
    p('fixture.dart:438:10 Upflow_super_method_arg_string__listen_async.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__listen_async extends Upflow_super_method_arg_string__listen_async {
  @override
  String pass(String x) {
    p('fixture.dart:445:10 Downflow_super_method_arg_string__listen_async.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:451:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__listen_async();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_super_method_arg_string__listen_async() async {
  p('fixture.dart:460:14 flow_super_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:465:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_super_method_arg_string__awaitfor {
  String pass(String x) {
    p('fixture.dart:477:10 Upflow_super_method_arg_string__awaitfor.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__awaitfor extends Upflow_super_method_arg_string__awaitfor {
  @override
  String pass(String x) {
    p('fixture.dart:484:10 Downflow_super_method_arg_string__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> flow_super_method_arg_string__awaitfor() async {
  p('fixture.dart:490:14 flow_super_method_arg_string__awaitfor');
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
    p('fixture.dart:504:10 Upctrl_2__await.pass');
    return x;
  }
}
class Downctrl_2__await extends Upctrl_2__await {
  @override
  String pass(String x) {
    p('fixture.dart:511:10 Downctrl_2__await.pass');
    return super.pass(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:517:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:526:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Upctrl_2__then {
  String pass(String x) {
    p('fixture.dart:533:10 Upctrl_2__then.pass');
    return x;
  }
}
class Downctrl_2__then extends Upctrl_2__then {
  @override
  String pass(String x) {
    p('fixture.dart:540:10 Downctrl_2__then.pass');
    return super.pass(x);
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:546:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:555:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Upctrl_2__listen {
  String pass(String x) {
    p('fixture.dart:563:10 Upctrl_2__listen.pass');
    return x;
  }
}
class Downctrl_2__listen extends Upctrl_2__listen {
  @override
  String pass(String x) {
    p('fixture.dart:570:10 Downctrl_2__listen.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:576:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:585:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:590:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_2__listen_async {
  String pass(String x) {
    p('fixture.dart:602:10 Upctrl_2__listen_async.pass');
    return x;
  }
}
class Downctrl_2__listen_async extends Upctrl_2__listen_async {
  @override
  String pass(String x) {
    p('fixture.dart:609:10 Downctrl_2__listen_async.pass');
    return super.pass(x);
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:615:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen_async();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:624:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:629:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_2__awaitfor {
  String pass(String x) {
    p('fixture.dart:641:10 Upctrl_2__awaitfor.pass');
    return x;
  }
}
class Downctrl_2__awaitfor extends Upctrl_2__awaitfor {
  @override
  String pass(String x) {
    p('fixture.dart:648:10 Downctrl_2__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:654:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__await': flow_super_method_arg__await, 'flow_super_method_arg__then': flow_super_method_arg__then, 'flow_super_method_arg__listen': flow_super_method_arg__listen, 'flow_super_method_arg__listen_async': flow_super_method_arg__listen_async, 'flow_super_method_arg__awaitfor': flow_super_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_super_method_arg_string__await': flow_super_method_arg_string__await, 'flow_super_method_arg_string__then': flow_super_method_arg_string__then, 'flow_super_method_arg_string__listen': flow_super_method_arg_string__listen, 'flow_super_method_arg_string__listen_async': flow_super_method_arg_string__listen_async, 'flow_super_method_arg_string__awaitfor': flow_super_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
