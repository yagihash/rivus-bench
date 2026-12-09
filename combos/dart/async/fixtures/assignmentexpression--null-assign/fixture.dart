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

class Fnflow_kept__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:117:12 Fnflow_kept__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:121:7 Fnflow_kept__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept__awaitfor() async {
  p('fixture.dart:127:14 flow_kept__awaitfor');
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
    p('fixture.dart:146:12 Fnflow_cond__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:150:7 Fnflow_cond__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:156:14 ctxAwaitI');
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
  p('fixture.dart:169:14 flow_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fnflow_cond__then {
  int? _n;
  int? get n {
    p('fixture.dart:177:12 Fnflow_cond__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:181:7 Fnflow_cond__then.n');
    _n = x;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:187:14 ctxThenI');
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
  p('fixture.dart:200:14 flow_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fnflow_cond__listen {
  int? _n;
  int? get n {
    p('fixture.dart:209:12 Fnflow_cond__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:213:7 Fnflow_cond__listen.n');
    _n = x;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:219:14 ctxListenI');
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
  p('fixture.dart:232:14 flow_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:237:68 func-lit');
    ctxPending = ctxListenI(ctxV);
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
    p('fixture.dart:250:12 Fnflow_cond__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:254:7 Fnflow_cond__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_cond__awaitfor() async {
  p('fixture.dart:260:14 flow_cond__awaitfor');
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
    p('fixture.dart:279:12 Fnctrl_1__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:283:7 Fnctrl_1__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:289:14 ctxAwaitC');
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
  p('fixture.dart:302:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fnctrl_1__then {
  int? _n;
  int? get n {
    p('fixture.dart:310:12 Fnctrl_1__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:314:7 Fnctrl_1__then.n');
    _n = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:320:14 ctxThenC');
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
  p('fixture.dart:333:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fnctrl_1__listen {
  int? _n;
  int? get n {
    p('fixture.dart:342:12 Fnctrl_1__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:346:7 Fnctrl_1__listen.n');
    _n = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:352:14 ctxListenC');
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
  p('fixture.dart:365:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:370:68 func-lit');
    ctxPending = ctxListenC(ctxV);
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
    p('fixture.dart:383:12 Fnctrl_1__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:387:7 Fnctrl_1__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:393:14 ctrl_1__awaitfor');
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
    p('fixture.dart:412:15 Fnflow_kept_string__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:416:7 Fnflow_kept_string__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:422:14 ctxAwaitSE');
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
  p('fixture.dart:435:14 flow_kept_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fnflow_kept_string__then {
  String? _n;
  String? get n {
    p('fixture.dart:443:15 Fnflow_kept_string__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:447:7 Fnflow_kept_string__then.n');
    _n = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:453:14 ctxThenSE');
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
  p('fixture.dart:466:14 flow_kept_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fnflow_kept_string__listen {
  String? _n;
  String? get n {
    p('fixture.dart:475:15 Fnflow_kept_string__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:479:7 Fnflow_kept_string__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:485:14 ctxListenSE');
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
  p('fixture.dart:498:14 flow_kept_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:503:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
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
    p('fixture.dart:516:15 Fnflow_kept_string__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:520:7 Fnflow_kept_string__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept_string__awaitfor() async {
  p('fixture.dart:526:14 flow_kept_string__awaitfor');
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
    p('fixture.dart:545:15 Fnctrl_2__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:549:7 Fnctrl_2__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:555:14 ctxAwaitSC');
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
  p('fixture.dart:568:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fnctrl_2__then {
  String? _n;
  String? get n {
    p('fixture.dart:576:15 Fnctrl_2__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:580:7 Fnctrl_2__then.n');
    _n = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:586:14 ctxThenSC');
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
  p('fixture.dart:599:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fnctrl_2__listen {
  String? _n;
  String? get n {
    p('fixture.dart:608:15 Fnctrl_2__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:612:7 Fnctrl_2__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:618:14 ctxListenSC');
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
  p('fixture.dart:631:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:636:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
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
    p('fixture.dart:649:15 Fnctrl_2__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:653:7 Fnctrl_2__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:659:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_kept__await': flow_kept__await, 'flow_kept__then': flow_kept__then, 'flow_kept__listen': flow_kept__listen, 'flow_kept__awaitfor': flow_kept__awaitfor, 'flow_cond__await': flow_cond__await, 'flow_cond__then': flow_cond__then, 'flow_cond__listen': flow_cond__listen, 'flow_cond__awaitfor': flow_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_kept_string__await': flow_kept_string__await, 'flow_kept_string__then': flow_kept_string__then, 'flow_kept_string__listen': flow_kept_string__listen, 'flow_kept_string__awaitfor': flow_kept_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
