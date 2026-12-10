import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_alias_mixin_super_arg__await.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__await on Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:18:7 Mxflow_alias_mixin_super_arg__await.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__await = Bsflow_alias_mixin_super_arg__await with Mxflow_alias_mixin_super_arg__await;

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__await() async {
  p('fixture.dart:34:14 flow_alias_mixin_super_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:41:7 Bsflow_alias_mixin_super_arg__then.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__then on Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:47:7 Mxflow_alias_mixin_super_arg__then.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__then = Bsflow_alias_mixin_super_arg__then with Mxflow_alias_mixin_super_arg__then;

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__then() async {
  p('fixture.dart:63:14 flow_alias_mixin_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:71:7 Bsflow_alias_mixin_super_arg__listen.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__listen on Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:77:7 Mxflow_alias_mixin_super_arg__listen.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__listen = Bsflow_alias_mixin_super_arg__listen with Mxflow_alias_mixin_super_arg__listen;

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__listen() async {
  p('fixture.dart:93:14 flow_alias_mixin_super_arg__listen');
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

class Bsflow_alias_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:110:7 Bsflow_alias_mixin_super_arg__listen_async.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__listen_async on Bsflow_alias_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:116:7 Mxflow_alias_mixin_super_arg__listen_async.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__listen_async = Bsflow_alias_mixin_super_arg__listen_async with Mxflow_alias_mixin_super_arg__listen_async;

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:123:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__listen_async();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__listen_async() async {
  p('fixture.dart:132:14 flow_alias_mixin_super_arg__listen_async');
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

class Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:149:7 Bsflow_alias_mixin_super_arg__awaitfor.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__awaitfor on Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:155:7 Mxflow_alias_mixin_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__awaitfor = Bsflow_alias_mixin_super_arg__awaitfor with Mxflow_alias_mixin_super_arg__awaitfor;

Future<void> flow_alias_mixin_super_arg__awaitfor() async {
  p('fixture.dart:162:14 flow_alias_mixin_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:176:7 Bsctrl_1__await.pass');
    return v;
  }
}
mixin Mxctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:182:7 Mxctrl_1__await.pass');
    return super.pass(v);
  }
}
class ABctrl_1__await = Bsctrl_1__await with Mxctrl_1__await;

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:205:7 Bsctrl_1__then.pass');
    return v;
  }
}
mixin Mxctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:211:7 Mxctrl_1__then.pass');
    return super.pass(v);
  }
}
class ABctrl_1__then = Bsctrl_1__then with Mxctrl_1__then;

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:218:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:235:7 Bsctrl_1__listen.pass');
    return v;
  }
}
mixin Mxctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:241:7 Mxctrl_1__listen.pass');
    return super.pass(v);
  }
}
class ABctrl_1__listen = Bsctrl_1__listen with Mxctrl_1__listen;

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:248:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__listen();
  final r = h.pass(a);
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

class Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:274:7 Bsctrl_1__listen_async.pass');
    return v;
  }
}
mixin Mxctrl_1__listen_async on Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:280:7 Mxctrl_1__listen_async.pass');
    return super.pass(v);
  }
}
class ABctrl_1__listen_async = Bsctrl_1__listen_async with Mxctrl_1__listen_async;

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:287:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__listen_async();
  final r = h.pass(a);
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

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:313:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}
mixin Mxctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:319:7 Mxctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}
class ABctrl_1__awaitfor = Bsctrl_1__awaitfor with Mxctrl_1__awaitfor;

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:326:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsflow_alias_mixin_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:340:10 Bsflow_alias_mixin_super_arg_string__await.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__await on Bsflow_alias_mixin_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:346:10 Mxflow_alias_mixin_super_arg_string__await.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__await = Bsflow_alias_mixin_super_arg_string__await with Mxflow_alias_mixin_super_arg_string__await;

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:353:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__await() async {
  p('fixture.dart:362:14 flow_alias_mixin_super_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:369:10 Bsflow_alias_mixin_super_arg_string__then.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__then on Bsflow_alias_mixin_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:375:10 Mxflow_alias_mixin_super_arg_string__then.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__then = Bsflow_alias_mixin_super_arg_string__then with Mxflow_alias_mixin_super_arg_string__then;

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__then() async {
  p('fixture.dart:391:14 flow_alias_mixin_super_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bsflow_alias_mixin_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:399:10 Bsflow_alias_mixin_super_arg_string__listen.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__listen on Bsflow_alias_mixin_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:405:10 Mxflow_alias_mixin_super_arg_string__listen.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__listen = Bsflow_alias_mixin_super_arg_string__listen with Mxflow_alias_mixin_super_arg_string__listen;

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:412:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__listen() async {
  p('fixture.dart:421:14 flow_alias_mixin_super_arg_string__listen');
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

class Bsflow_alias_mixin_super_arg_string__listen_async {
  String pass(String v) {
    p('fixture.dart:438:10 Bsflow_alias_mixin_super_arg_string__listen_async.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__listen_async on Bsflow_alias_mixin_super_arg_string__listen_async {
  String pass(String v) {
    p('fixture.dart:444:10 Mxflow_alias_mixin_super_arg_string__listen_async.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__listen_async = Bsflow_alias_mixin_super_arg_string__listen_async with Mxflow_alias_mixin_super_arg_string__listen_async;

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:451:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__listen_async();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__listen_async() async {
  p('fixture.dart:460:14 flow_alias_mixin_super_arg_string__listen_async');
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

class Bsflow_alias_mixin_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:477:10 Bsflow_alias_mixin_super_arg_string__awaitfor.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__awaitfor on Bsflow_alias_mixin_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:483:10 Mxflow_alias_mixin_super_arg_string__awaitfor.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__awaitfor = Bsflow_alias_mixin_super_arg_string__awaitfor with Mxflow_alias_mixin_super_arg_string__awaitfor;

Future<void> flow_alias_mixin_super_arg_string__awaitfor() async {
  p('fixture.dart:490:14 flow_alias_mixin_super_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

class Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:504:10 Bsctrl_2__await.pass');
    return v;
  }
}
mixin Mxctrl_2__await on Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:510:10 Mxctrl_2__await.pass');
    return super.pass(v);
  }
}
class ABctrl_2__await = Bsctrl_2__await with Mxctrl_2__await;

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:517:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:526:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:533:10 Bsctrl_2__then.pass');
    return v;
  }
}
mixin Mxctrl_2__then on Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:539:10 Mxctrl_2__then.pass');
    return super.pass(v);
  }
}
class ABctrl_2__then = Bsctrl_2__then with Mxctrl_2__then;

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:546:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:555:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:563:10 Bsctrl_2__listen.pass');
    return v;
  }
}
mixin Mxctrl_2__listen on Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:569:10 Mxctrl_2__listen.pass');
    return super.pass(v);
  }
}
class ABctrl_2__listen = Bsctrl_2__listen with Mxctrl_2__listen;

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:576:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__listen();
  final r = h.pass(a);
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

class Bsctrl_2__listen_async {
  String pass(String v) {
    p('fixture.dart:602:10 Bsctrl_2__listen_async.pass');
    return v;
  }
}
mixin Mxctrl_2__listen_async on Bsctrl_2__listen_async {
  String pass(String v) {
    p('fixture.dart:608:10 Mxctrl_2__listen_async.pass');
    return super.pass(v);
  }
}
class ABctrl_2__listen_async = Bsctrl_2__listen_async with Mxctrl_2__listen_async;

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:615:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__listen_async();
  final r = h.pass(a);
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

class Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:641:10 Bsctrl_2__awaitfor.pass');
    return v;
  }
}
mixin Mxctrl_2__awaitfor on Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:647:10 Mxctrl_2__awaitfor.pass');
    return super.pass(v);
  }
}
class ABctrl_2__awaitfor = Bsctrl_2__awaitfor with Mxctrl_2__awaitfor;

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:654:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__await': flow_alias_mixin_super_arg__await, 'flow_alias_mixin_super_arg__then': flow_alias_mixin_super_arg__then, 'flow_alias_mixin_super_arg__listen': flow_alias_mixin_super_arg__listen, 'flow_alias_mixin_super_arg__listen_async': flow_alias_mixin_super_arg__listen_async, 'flow_alias_mixin_super_arg__awaitfor': flow_alias_mixin_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_alias_mixin_super_arg_string__await': flow_alias_mixin_super_arg_string__await, 'flow_alias_mixin_super_arg_string__then': flow_alias_mixin_super_arg_string__then, 'flow_alias_mixin_super_arg_string__listen': flow_alias_mixin_super_arg_string__listen, 'flow_alias_mixin_super_arg_string__listen_async': flow_alias_mixin_super_arg_string__listen_async, 'flow_alias_mixin_super_arg_string__awaitfor': flow_alias_mixin_super_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
