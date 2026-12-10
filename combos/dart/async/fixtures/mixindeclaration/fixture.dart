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

mixin Passflow_mixin_method_arg__listen_async {
  int pass(int x) {
    p('fixture.dart:92:7 Passflow_mixin_method_arg__listen_async.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__listen_async with Passflow_mixin_method_arg__listen_async {}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:99:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_method_arg__listen_async() async {
  p('fixture.dart:108:14 flow_mixin_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:113:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passflow_mixin_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:125:7 Passflow_mixin_method_arg__awaitfor.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__awaitfor with Passflow_mixin_method_arg__awaitfor {}

Future<void> flow_mixin_method_arg__awaitfor() async {
  p('fixture.dart:132:14 flow_mixin_method_arg__awaitfor');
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
    p('fixture.dart:146:7 Passctrl_1__await.pass');
    return x;
  }
}
class Hostctrl_1__await with Passctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

mixin Passctrl_1__then {
  int pass(int x) {
    p('fixture.dart:169:7 Passctrl_1__then.pass');
    return x;
  }
}
class Hostctrl_1__then with Passctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:176:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

mixin Passctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:193:7 Passctrl_1__listen.pass');
    return x;
  }
}
class Hostctrl_1__listen with Passctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:200:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_1__listen_async {
  int pass(int x) {
    p('fixture.dart:226:7 Passctrl_1__listen_async.pass');
    return x;
  }
}
class Hostctrl_1__listen_async with Passctrl_1__listen_async {}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:233:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:259:7 Passctrl_1__awaitfor.pass');
    return x;
  }
}
class Hostctrl_1__awaitfor with Passctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:266:14 ctrl_1__awaitfor');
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
    p('fixture.dart:280:10 Passflow_mixin_method_arg_string__await.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__await with Passflow_mixin_method_arg_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:287:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__await() async {
  p('fixture.dart:296:14 flow_mixin_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

mixin Passflow_mixin_method_arg_string__then {
  String pass(String x) {
    p('fixture.dart:303:10 Passflow_mixin_method_arg_string__then.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__then with Passflow_mixin_method_arg_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:310:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__then() async {
  p('fixture.dart:319:14 flow_mixin_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

mixin Passflow_mixin_method_arg_string__listen {
  String pass(String x) {
    p('fixture.dart:327:10 Passflow_mixin_method_arg_string__listen.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__listen with Passflow_mixin_method_arg_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:334:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__listen() async {
  p('fixture.dart:343:14 flow_mixin_method_arg_string__listen');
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

mixin Passflow_mixin_method_arg_string__listen_async {
  String pass(String x) {
    p('fixture.dart:360:10 Passflow_mixin_method_arg_string__listen_async.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__listen_async with Passflow_mixin_method_arg_string__listen_async {}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:367:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_method_arg_string__listen_async() async {
  p('fixture.dart:376:14 flow_mixin_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:381:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passflow_mixin_method_arg_string__awaitfor {
  String pass(String x) {
    p('fixture.dart:393:10 Passflow_mixin_method_arg_string__awaitfor.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__awaitfor with Passflow_mixin_method_arg_string__awaitfor {}

Future<void> flow_mixin_method_arg_string__awaitfor() async {
  p('fixture.dart:400:14 flow_mixin_method_arg_string__awaitfor');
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
    p('fixture.dart:414:10 Passctrl_2__await.pass');
    return x;
  }
}
class Hostctrl_2__await with Passctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:421:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:430:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

mixin Passctrl_2__then {
  String pass(String x) {
    p('fixture.dart:437:10 Passctrl_2__then.pass');
    return x;
  }
}
class Hostctrl_2__then with Passctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:444:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:453:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

mixin Passctrl_2__listen {
  String pass(String x) {
    p('fixture.dart:461:10 Passctrl_2__listen.pass');
    return x;
  }
}
class Hostctrl_2__listen with Passctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:468:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:477:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:482:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_2__listen_async {
  String pass(String x) {
    p('fixture.dart:494:10 Passctrl_2__listen_async.pass');
    return x;
  }
}
class Hostctrl_2__listen_async with Passctrl_2__listen_async {}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:501:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:510:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:515:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

mixin Passctrl_2__awaitfor {
  String pass(String x) {
    p('fixture.dart:527:10 Passctrl_2__awaitfor.pass');
    return x;
  }
}
class Hostctrl_2__awaitfor with Passctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:534:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__await': flow_mixin_method_arg__await, 'flow_mixin_method_arg__then': flow_mixin_method_arg__then, 'flow_mixin_method_arg__listen': flow_mixin_method_arg__listen, 'flow_mixin_method_arg__listen_async': flow_mixin_method_arg__listen_async, 'flow_mixin_method_arg__awaitfor': flow_mixin_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_mixin_method_arg_string__await': flow_mixin_method_arg_string__await, 'flow_mixin_method_arg_string__then': flow_mixin_method_arg_string__then, 'flow_mixin_method_arg_string__listen': flow_mixin_method_arg_string__listen, 'flow_mixin_method_arg_string__listen_async': flow_mixin_method_arg_string__listen_async, 'flow_mixin_method_arg_string__awaitfor': flow_mixin_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
