import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__await {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__await extends Bqflow_extension_on_sub_method_arg__await {}

extension SqExtflow_extension_on_sub_method_arg__await on Sqflow_extension_on_sub_method_arg__await {
  int addSub(int by) {
    p('fixture.dart:18:7 SqExtflow_extension_on_sub_method_arg__await.addSub');
    return v + by;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__await();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__await() async {
  p('fixture.dart:33:14 flow_extension_on_sub_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bqflow_extension_on_sub_method_arg__then {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__then extends Bqflow_extension_on_sub_method_arg__then {}

extension SqExtflow_extension_on_sub_method_arg__then on Sqflow_extension_on_sub_method_arg__then {
  int addSub(int by) {
    p('fixture.dart:46:7 SqExtflow_extension_on_sub_method_arg__then.addSub');
    return v + by;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:52:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__then();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__then() async {
  p('fixture.dart:61:14 flow_extension_on_sub_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bqflow_extension_on_sub_method_arg__listen {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__listen extends Bqflow_extension_on_sub_method_arg__listen {}

extension SqExtflow_extension_on_sub_method_arg__listen on Sqflow_extension_on_sub_method_arg__listen {
  int addSub(int by) {
    p('fixture.dart:75:7 SqExtflow_extension_on_sub_method_arg__listen.addSub');
    return v + by;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:81:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__listen();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__listen() async {
  p('fixture.dart:90:14 flow_extension_on_sub_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:95:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqflow_extension_on_sub_method_arg__listen_async {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__listen_async extends Bqflow_extension_on_sub_method_arg__listen_async {}

extension SqExtflow_extension_on_sub_method_arg__listen_async on Sqflow_extension_on_sub_method_arg__listen_async {
  int addSub(int by) {
    p('fixture.dart:113:7 SqExtflow_extension_on_sub_method_arg__listen_async.addSub');
    return v + by;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:119:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__listen_async();
  final r = s.addSub(a);
  sink(r);
}

Future<void> flow_extension_on_sub_method_arg__listen_async() async {
  p('fixture.dart:128:14 flow_extension_on_sub_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:133:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqflow_extension_on_sub_method_arg__awaitfor {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__awaitfor extends Bqflow_extension_on_sub_method_arg__awaitfor {}

extension SqExtflow_extension_on_sub_method_arg__awaitfor on Sqflow_extension_on_sub_method_arg__awaitfor {
  int addSub(int by) {
    p('fixture.dart:151:7 SqExtflow_extension_on_sub_method_arg__awaitfor.addSub');
    return v + by;
  }
}

Future<void> flow_extension_on_sub_method_arg__awaitfor() async {
  p('fixture.dart:157:14 flow_extension_on_sub_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__awaitfor();
    final r = s.addSub(a);
    sink(r);
  }
}

class Bqctrl_1__await {
  int v = 0;
}

class Sqctrl_1__await extends Bqctrl_1__await {}

extension SqExtctrl_1__await on Sqctrl_1__await {
  int addSub(int by) {
    p('fixture.dart:177:7 SqExtctrl_1__await.addSub');
    return v + by;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:183:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__await();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:192:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bqctrl_1__then {
  int v = 0;
}

class Sqctrl_1__then extends Bqctrl_1__then {}

extension SqExtctrl_1__then on Sqctrl_1__then {
  int addSub(int by) {
    p('fixture.dart:205:7 SqExtctrl_1__then.addSub');
    return v + by;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:211:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__then();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:220:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bqctrl_1__listen {
  int v = 0;
}

class Sqctrl_1__listen extends Bqctrl_1__listen {}

extension SqExtctrl_1__listen on Sqctrl_1__listen {
  int addSub(int by) {
    p('fixture.dart:234:7 SqExtctrl_1__listen.addSub');
    return v + by;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:240:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__listen();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:249:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:254:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqctrl_1__listen_async {
  int v = 0;
}

class Sqctrl_1__listen_async extends Bqctrl_1__listen_async {}

extension SqExtctrl_1__listen_async on Sqctrl_1__listen_async {
  int addSub(int by) {
    p('fixture.dart:272:7 SqExtctrl_1__listen_async.addSub');
    return v + by;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:278:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__listen_async();
  final r = s.addSub(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:287:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:292:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqctrl_1__awaitfor {
  int v = 0;
}

class Sqctrl_1__awaitfor extends Bqctrl_1__awaitfor {}

extension SqExtctrl_1__awaitfor on Sqctrl_1__awaitfor {
  int addSub(int by) {
    p('fixture.dart:310:7 SqExtctrl_1__awaitfor.addSub');
    return v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:316:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__awaitfor();
    final r = s.addSub(a);
    sink(r);
  }
}

class Bqflow_extension_on_sub_method_arg_string__await {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__await extends Bqflow_extension_on_sub_method_arg_string__await {}

extension SqExtflow_extension_on_sub_method_arg_string__await on Sqflow_extension_on_sub_method_arg_string__await {
  String addSub(String by) {
    p('fixture.dart:336:10 SqExtflow_extension_on_sub_method_arg_string__await.addSub');
    return v + by;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:342:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__await();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__await() async {
  p('fixture.dart:351:14 flow_extension_on_sub_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__then {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__then extends Bqflow_extension_on_sub_method_arg_string__then {}

extension SqExtflow_extension_on_sub_method_arg_string__then on Sqflow_extension_on_sub_method_arg_string__then {
  String addSub(String by) {
    p('fixture.dart:364:10 SqExtflow_extension_on_sub_method_arg_string__then.addSub');
    return v + by;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:370:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__then();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__then() async {
  p('fixture.dart:379:14 flow_extension_on_sub_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bqflow_extension_on_sub_method_arg_string__listen {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__listen extends Bqflow_extension_on_sub_method_arg_string__listen {}

extension SqExtflow_extension_on_sub_method_arg_string__listen on Sqflow_extension_on_sub_method_arg_string__listen {
  String addSub(String by) {
    p('fixture.dart:393:10 SqExtflow_extension_on_sub_method_arg_string__listen.addSub');
    return v + by;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:399:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__listen();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__listen() async {
  p('fixture.dart:408:14 flow_extension_on_sub_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:413:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqflow_extension_on_sub_method_arg_string__listen_async {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__listen_async extends Bqflow_extension_on_sub_method_arg_string__listen_async {}

extension SqExtflow_extension_on_sub_method_arg_string__listen_async on Sqflow_extension_on_sub_method_arg_string__listen_async {
  String addSub(String by) {
    p('fixture.dart:431:10 SqExtflow_extension_on_sub_method_arg_string__listen_async.addSub');
    return v + by;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:437:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__listen_async();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> flow_extension_on_sub_method_arg_string__listen_async() async {
  p('fixture.dart:446:14 flow_extension_on_sub_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:451:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqflow_extension_on_sub_method_arg_string__awaitfor {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__awaitfor extends Bqflow_extension_on_sub_method_arg_string__awaitfor {}

extension SqExtflow_extension_on_sub_method_arg_string__awaitfor on Sqflow_extension_on_sub_method_arg_string__awaitfor {
  String addSub(String by) {
    p('fixture.dart:469:10 SqExtflow_extension_on_sub_method_arg_string__awaitfor.addSub');
    return v + by;
  }
}

Future<void> flow_extension_on_sub_method_arg_string__awaitfor() async {
  p('fixture.dart:475:14 flow_extension_on_sub_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final s = Sqflow_extension_on_sub_method_arg_string__awaitfor();
    final r = s.addSub(a);
    sinkString(r);
  }
}

class Bqctrl_2__await {
  String v = "";
}

class Sqctrl_2__await extends Bqctrl_2__await {}

extension SqExtctrl_2__await on Sqctrl_2__await {
  String addSub(String by) {
    p('fixture.dart:495:10 SqExtctrl_2__await.addSub');
    return v + by;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:501:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__await();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:510:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bqctrl_2__then {
  String v = "";
}

class Sqctrl_2__then extends Bqctrl_2__then {}

extension SqExtctrl_2__then on Sqctrl_2__then {
  String addSub(String by) {
    p('fixture.dart:523:10 SqExtctrl_2__then.addSub');
    return v + by;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:529:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__then();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:538:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bqctrl_2__listen {
  String v = "";
}

class Sqctrl_2__listen extends Bqctrl_2__listen {}

extension SqExtctrl_2__listen on Sqctrl_2__listen {
  String addSub(String by) {
    p('fixture.dart:552:10 SqExtctrl_2__listen.addSub');
    return v + by;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:558:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__listen();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:567:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:572:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqctrl_2__listen_async {
  String v = "";
}

class Sqctrl_2__listen_async extends Bqctrl_2__listen_async {}

extension SqExtctrl_2__listen_async on Sqctrl_2__listen_async {
  String addSub(String by) {
    p('fixture.dart:590:10 SqExtctrl_2__listen_async.addSub');
    return v + by;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:596:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__listen_async();
  final r = s.addSub(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:605:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:610:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bqctrl_2__awaitfor {
  String v = "";
}

class Sqctrl_2__awaitfor extends Bqctrl_2__awaitfor {}

extension SqExtctrl_2__awaitfor on Sqctrl_2__awaitfor {
  String addSub(String by) {
    p('fixture.dart:628:10 SqExtctrl_2__awaitfor.addSub');
    return v + by;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:634:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final s = Sqctrl_2__awaitfor();
    final r = s.addSub(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__await': flow_extension_on_sub_method_arg__await, 'flow_extension_on_sub_method_arg__then': flow_extension_on_sub_method_arg__then, 'flow_extension_on_sub_method_arg__listen': flow_extension_on_sub_method_arg__listen, 'flow_extension_on_sub_method_arg__listen_async': flow_extension_on_sub_method_arg__listen_async, 'flow_extension_on_sub_method_arg__awaitfor': flow_extension_on_sub_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extension_on_sub_method_arg_string__await': flow_extension_on_sub_method_arg_string__await, 'flow_extension_on_sub_method_arg_string__then': flow_extension_on_sub_method_arg_string__then, 'flow_extension_on_sub_method_arg_string__listen': flow_extension_on_sub_method_arg_string__listen, 'flow_extension_on_sub_method_arg_string__listen_async': flow_extension_on_sub_method_arg_string__listen_async, 'flow_extension_on_sub_method_arg_string__awaitfor': flow_extension_on_sub_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
