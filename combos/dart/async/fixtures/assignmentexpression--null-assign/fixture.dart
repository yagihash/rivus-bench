import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__await {
  int? _n;
  int? get n {
    p('fixture.dart:13:12 Fnflow_kept__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:17:7 Fnflow_kept__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__await() async {
  p('fixture.dart:36:14 flow_kept__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fnflow_kept__then {
  int? _n;
  int? get n {
    p('fixture.dart:44:12 Fnflow_kept__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:48:7 Fnflow_kept__then.n');
    _n = x;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__then() async {
  p('fixture.dart:67:14 flow_kept__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fnflow_kept__listen {
  int? _n;
  int? get n {
    p('fixture.dart:76:12 Fnflow_kept__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:80:7 Fnflow_kept__listen.n');
    _n = x;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:86:14 ctxListenE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__listen() async {
  p('fixture.dart:99:14 flow_kept__listen');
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

class Fnflow_kept__listen_async {
  int? _n;
  int? get n {
    p('fixture.dart:117:12 Fnflow_kept__listen_async.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:121:7 Fnflow_kept__listen_async.n');
    _n = x;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:127:14 ctxListenAE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__listen_async();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_kept__listen_async() async {
  p('fixture.dart:140:14 flow_kept__listen_async');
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

class Fnflow_kept__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:158:12 Fnflow_kept__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:162:7 Fnflow_kept__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept__awaitfor() async {
  p('fixture.dart:168:14 flow_kept__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class Fnflow_cond__await {
  int? _n;
  int? get n {
    p('fixture.dart:187:12 Fnflow_cond__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:191:7 Fnflow_cond__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:197:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__await() async {
  p('fixture.dart:210:14 flow_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fnflow_cond__then {
  int? _n;
  int? get n {
    p('fixture.dart:218:12 Fnflow_cond__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:222:7 Fnflow_cond__then.n');
    _n = x;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:228:14 ctxThenI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__then() async {
  p('fixture.dart:241:14 flow_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fnflow_cond__listen {
  int? _n;
  int? get n {
    p('fixture.dart:250:12 Fnflow_cond__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:254:7 Fnflow_cond__listen.n');
    _n = x;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:260:14 ctxListenI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__listen() async {
  p('fixture.dart:273:14 flow_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:278:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnflow_cond__listen_async {
  int? _n;
  int? get n {
    p('fixture.dart:291:12 Fnflow_cond__listen_async.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:295:7 Fnflow_cond__listen_async.n');
    _n = x;
  }
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:301:14 ctxListenAI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__listen_async();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> flow_cond__listen_async() async {
  p('fixture.dart:314:14 flow_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:319:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnflow_cond__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:332:12 Fnflow_cond__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:336:7 Fnflow_cond__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_cond__awaitfor() async {
  p('fixture.dart:342:14 flow_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class Fnctrl_1__await {
  int? _n;
  int? get n {
    p('fixture.dart:361:12 Fnctrl_1__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:365:7 Fnctrl_1__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:371:14 ctxAwaitC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:384:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fnctrl_1__then {
  int? _n;
  int? get n {
    p('fixture.dart:392:12 Fnctrl_1__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:396:7 Fnctrl_1__then.n');
    _n = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:402:14 ctxThenC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:415:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fnctrl_1__listen {
  int? _n;
  int? get n {
    p('fixture.dart:424:12 Fnctrl_1__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:428:7 Fnctrl_1__listen.n');
    _n = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:434:14 ctxListenC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:447:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:452:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnctrl_1__listen_async {
  int? _n;
  int? get n {
    p('fixture.dart:465:12 Fnctrl_1__listen_async.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:469:7 Fnctrl_1__listen_async.n');
    _n = x;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:475:14 ctxListenAC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__listen_async();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:488:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:493:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnctrl_1__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:506:12 Fnctrl_1__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:510:7 Fnctrl_1__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:516:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class Fnflow_kept_string__await {
  String? _n;
  String? get n {
    p('fixture.dart:535:15 Fnflow_kept_string__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:539:7 Fnflow_kept_string__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:545:14 ctxAwaitSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__await() async {
  p('fixture.dart:558:14 flow_kept_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fnflow_kept_string__then {
  String? _n;
  String? get n {
    p('fixture.dart:566:15 Fnflow_kept_string__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:570:7 Fnflow_kept_string__then.n');
    _n = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:576:14 ctxThenSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__then() async {
  p('fixture.dart:589:14 flow_kept_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fnflow_kept_string__listen {
  String? _n;
  String? get n {
    p('fixture.dart:598:15 Fnflow_kept_string__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:602:7 Fnflow_kept_string__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:608:14 ctxListenSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__listen() async {
  p('fixture.dart:621:14 flow_kept_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:626:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnflow_kept_string__listen_async {
  String? _n;
  String? get n {
    p('fixture.dart:639:15 Fnflow_kept_string__listen_async.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:643:7 Fnflow_kept_string__listen_async.n');
    _n = x;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:649:14 ctxListenASE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__listen_async();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> flow_kept_string__listen_async() async {
  p('fixture.dart:662:14 flow_kept_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:667:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnflow_kept_string__awaitfor {
  String? _n;
  String? get n {
    p('fixture.dart:680:15 Fnflow_kept_string__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:684:7 Fnflow_kept_string__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept_string__awaitfor() async {
  p('fixture.dart:690:14 flow_kept_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final o = Fnflow_kept_string__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

class Fnctrl_2__await {
  String? _n;
  String? get n {
    p('fixture.dart:709:15 Fnctrl_2__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:713:7 Fnctrl_2__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:719:14 ctxAwaitSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__await();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:732:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fnctrl_2__then {
  String? _n;
  String? get n {
    p('fixture.dart:740:15 Fnctrl_2__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:744:7 Fnctrl_2__then.n');
    _n = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:750:14 ctxThenSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__then();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:763:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fnctrl_2__listen {
  String? _n;
  String? get n {
    p('fixture.dart:772:15 Fnctrl_2__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:776:7 Fnctrl_2__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:782:14 ctxListenSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__listen();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:795:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:800:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnctrl_2__listen_async {
  String? _n;
  String? get n {
    p('fixture.dart:813:15 Fnctrl_2__listen_async.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:817:7 Fnctrl_2__listen_async.n');
    _n = x;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:823:14 ctxListenASC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__listen_async();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:836:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:841:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Fnctrl_2__awaitfor {
  String? _n;
  String? get n {
    p('fixture.dart:854:15 Fnctrl_2__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:858:7 Fnctrl_2__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:864:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fnctrl_2__awaitfor();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__await': flow_kept__await, 'flow_kept__then': flow_kept__then, 'flow_kept__listen': flow_kept__listen, 'flow_kept__listen_async': flow_kept__listen_async, 'flow_kept__awaitfor': flow_kept__awaitfor, 'flow_cond__await': flow_cond__await, 'flow_cond__then': flow_cond__then, 'flow_cond__listen': flow_cond__listen, 'flow_cond__listen_async': flow_cond__listen_async, 'flow_cond__awaitfor': flow_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_kept_string__await': flow_kept_string__await, 'flow_kept_string__then': flow_kept_string__then, 'flow_kept_string__listen': flow_kept_string__listen, 'flow_kept_string__listen_async': flow_kept_string__listen_async, 'flow_kept_string__awaitfor': flow_kept_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
