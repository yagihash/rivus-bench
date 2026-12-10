import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_mixin_on_super_arg__await.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__await on Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:19:7 Moflow_mixin_on_super_arg__await.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__await extends Bsflow_mixin_on_super_arg__await with Moflow_mixin_on_super_arg__await {}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:27:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__await() async {
  p('fixture.dart:36:14 flow_mixin_on_super_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:43:7 Bsflow_mixin_on_super_arg__then.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__then on Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:50:7 Moflow_mixin_on_super_arg__then.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__then extends Bsflow_mixin_on_super_arg__then with Moflow_mixin_on_super_arg__then {}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__then() async {
  p('fixture.dart:67:14 flow_mixin_on_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:75:7 Bsflow_mixin_on_super_arg__listen.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__listen on Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:82:7 Moflow_mixin_on_super_arg__listen.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__listen extends Bsflow_mixin_on_super_arg__listen with Moflow_mixin_on_super_arg__listen {}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:90:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__listen() async {
  p('fixture.dart:99:14 flow_mixin_on_super_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:104:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsflow_mixin_on_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:116:7 Bsflow_mixin_on_super_arg__listen_async.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__listen_async on Bsflow_mixin_on_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:123:7 Moflow_mixin_on_super_arg__listen_async.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__listen_async extends Bsflow_mixin_on_super_arg__listen_async with Moflow_mixin_on_super_arg__listen_async {}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:131:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__listen_async() async {
  p('fixture.dart:140:14 flow_mixin_on_super_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:145:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:157:7 Bsflow_mixin_on_super_arg__awaitfor.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__awaitfor on Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:164:7 Moflow_mixin_on_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__awaitfor extends Bsflow_mixin_on_super_arg__awaitfor with Moflow_mixin_on_super_arg__awaitfor {}

Future<void> flow_mixin_on_super_arg__awaitfor() async {
  p('fixture.dart:172:14 flow_mixin_on_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:186:7 Bsctrl_1__await.pass');
    return v;
  }
}

mixin Moctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:193:7 Moctrl_1__await.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__await extends Bsctrl_1__await with Moctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:201:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:210:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:217:7 Bsctrl_1__then.pass');
    return v;
  }
}

mixin Moctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:224:7 Moctrl_1__then.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__then extends Bsctrl_1__then with Moctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:232:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:241:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:249:7 Bsctrl_1__listen.pass');
    return v;
  }
}

mixin Moctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:256:7 Moctrl_1__listen.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__listen extends Bsctrl_1__listen with Moctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:264:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:273:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:278:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:290:7 Bsctrl_1__listen_async.pass');
    return v;
  }
}

mixin Moctrl_1__listen_async on Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:297:7 Moctrl_1__listen_async.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__listen_async extends Bsctrl_1__listen_async with Moctrl_1__listen_async {}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:305:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:314:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:319:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:331:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}

mixin Moctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:338:7 Moctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__awaitfor extends Bsctrl_1__awaitfor with Moctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:346:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsflow_mixin_on_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:360:10 Bsflow_mixin_on_super_arg_string__await.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__await on Bsflow_mixin_on_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:367:10 Moflow_mixin_on_super_arg_string__await.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__await extends Bsflow_mixin_on_super_arg_string__await with Moflow_mixin_on_super_arg_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:375:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__await() async {
  p('fixture.dart:384:14 flow_mixin_on_super_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bsflow_mixin_on_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:391:10 Bsflow_mixin_on_super_arg_string__then.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__then on Bsflow_mixin_on_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:398:10 Moflow_mixin_on_super_arg_string__then.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__then extends Bsflow_mixin_on_super_arg_string__then with Moflow_mixin_on_super_arg_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:406:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__then() async {
  p('fixture.dart:415:14 flow_mixin_on_super_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bsflow_mixin_on_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:423:10 Bsflow_mixin_on_super_arg_string__listen.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__listen on Bsflow_mixin_on_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:430:10 Moflow_mixin_on_super_arg_string__listen.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__listen extends Bsflow_mixin_on_super_arg_string__listen with Moflow_mixin_on_super_arg_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:438:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__listen() async {
  p('fixture.dart:447:14 flow_mixin_on_super_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:452:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsflow_mixin_on_super_arg_string__listen_async {
  String pass(String v) {
    p('fixture.dart:464:10 Bsflow_mixin_on_super_arg_string__listen_async.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__listen_async on Bsflow_mixin_on_super_arg_string__listen_async {
  String pass(String v) {
    p('fixture.dart:471:10 Moflow_mixin_on_super_arg_string__listen_async.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__listen_async extends Bsflow_mixin_on_super_arg_string__listen_async with Moflow_mixin_on_super_arg_string__listen_async {}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:479:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__listen_async() async {
  p('fixture.dart:488:14 flow_mixin_on_super_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:493:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsflow_mixin_on_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:505:10 Bsflow_mixin_on_super_arg_string__awaitfor.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__awaitfor on Bsflow_mixin_on_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:512:10 Moflow_mixin_on_super_arg_string__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__awaitfor extends Bsflow_mixin_on_super_arg_string__awaitfor with Moflow_mixin_on_super_arg_string__awaitfor {}

Future<void> flow_mixin_on_super_arg_string__awaitfor() async {
  p('fixture.dart:520:14 flow_mixin_on_super_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = Hsflow_mixin_on_super_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

class Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:534:10 Bsctrl_2__await.pass');
    return v;
  }
}

mixin Moctrl_2__await on Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:541:10 Moctrl_2__await.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__await extends Bsctrl_2__await with Moctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:549:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:558:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:565:10 Bsctrl_2__then.pass');
    return v;
  }
}

mixin Moctrl_2__then on Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:572:10 Moctrl_2__then.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__then extends Bsctrl_2__then with Moctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:580:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:589:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:597:10 Bsctrl_2__listen.pass');
    return v;
  }
}

mixin Moctrl_2__listen on Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:604:10 Moctrl_2__listen.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__listen extends Bsctrl_2__listen with Moctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:612:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:621:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:626:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsctrl_2__listen_async {
  String pass(String v) {
    p('fixture.dart:638:10 Bsctrl_2__listen_async.pass');
    return v;
  }
}

mixin Moctrl_2__listen_async on Bsctrl_2__listen_async {
  String pass(String v) {
    p('fixture.dart:645:10 Moctrl_2__listen_async.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__listen_async extends Bsctrl_2__listen_async with Moctrl_2__listen_async {}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:653:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:662:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:667:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:679:10 Bsctrl_2__awaitfor.pass');
    return v;
  }
}

mixin Moctrl_2__awaitfor on Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:686:10 Moctrl_2__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__awaitfor extends Bsctrl_2__awaitfor with Moctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:694:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = Hsctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__await': flow_mixin_on_super_arg__await, 'flow_mixin_on_super_arg__then': flow_mixin_on_super_arg__then, 'flow_mixin_on_super_arg__listen': flow_mixin_on_super_arg__listen, 'flow_mixin_on_super_arg__listen_async': flow_mixin_on_super_arg__listen_async, 'flow_mixin_on_super_arg__awaitfor': flow_mixin_on_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_mixin_on_super_arg_string__await': flow_mixin_on_super_arg_string__await, 'flow_mixin_on_super_arg_string__then': flow_mixin_on_super_arg_string__then, 'flow_mixin_on_super_arg_string__listen': flow_mixin_on_super_arg_string__listen, 'flow_mixin_on_super_arg_string__listen_async': flow_mixin_on_super_arg_string__listen_async, 'flow_mixin_on_super_arg_string__awaitfor': flow_mixin_on_super_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
