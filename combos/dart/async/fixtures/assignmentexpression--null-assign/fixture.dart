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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fnflow_kept__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:112:12 Fnflow_kept__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:116:7 Fnflow_kept__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept__awaitfor() async {
  p('fixture.dart:122:14 flow_kept__awaitfor');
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
    p('fixture.dart:141:12 Fnflow_cond__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:145:7 Fnflow_cond__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:151:14 ctxAwaitI');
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
  p('fixture.dart:164:14 flow_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fnflow_cond__then {
  int? _n;
  int? get n {
    p('fixture.dart:172:12 Fnflow_cond__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:176:7 Fnflow_cond__then.n');
    _n = x;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:182:14 ctxThenI');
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
  p('fixture.dart:195:14 flow_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fnflow_cond__listen {
  int? _n;
  int? get n {
    p('fixture.dart:204:12 Fnflow_cond__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:208:7 Fnflow_cond__listen.n');
    _n = x;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:214:14 ctxListenI');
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
  p('fixture.dart:227:14 flow_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fnflow_cond__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:240:12 Fnflow_cond__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:244:7 Fnflow_cond__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_cond__awaitfor() async {
  p('fixture.dart:250:14 flow_cond__awaitfor');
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
    p('fixture.dart:269:12 Fnctrl_1__await.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:273:7 Fnctrl_1__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:279:14 ctxAwaitC');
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
  p('fixture.dart:292:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fnctrl_1__then {
  int? _n;
  int? get n {
    p('fixture.dart:300:12 Fnctrl_1__then.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:304:7 Fnctrl_1__then.n');
    _n = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:310:14 ctxThenC');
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
  p('fixture.dart:323:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fnctrl_1__listen {
  int? _n;
  int? get n {
    p('fixture.dart:332:12 Fnctrl_1__listen.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:336:7 Fnctrl_1__listen.n');
    _n = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:342:14 ctxListenC');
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
  p('fixture.dart:355:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fnctrl_1__awaitfor {
  int? _n;
  int? get n {
    p('fixture.dart:368:12 Fnctrl_1__awaitfor.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:372:7 Fnctrl_1__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:378:14 ctrl_1__awaitfor');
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
    p('fixture.dart:397:15 Fnflow_kept_string__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:401:7 Fnflow_kept_string__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:407:14 ctxAwaitSE');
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
  p('fixture.dart:420:14 flow_kept_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fnflow_kept_string__then {
  String? _n;
  String? get n {
    p('fixture.dart:428:15 Fnflow_kept_string__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:432:7 Fnflow_kept_string__then.n');
    _n = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:438:14 ctxThenSE');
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
  p('fixture.dart:451:14 flow_kept_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fnflow_kept_string__listen {
  String? _n;
  String? get n {
    p('fixture.dart:460:15 Fnflow_kept_string__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:464:7 Fnflow_kept_string__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:470:14 ctxListenSE');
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
  p('fixture.dart:483:14 flow_kept_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fnflow_kept_string__awaitfor {
  String? _n;
  String? get n {
    p('fixture.dart:496:15 Fnflow_kept_string__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:500:7 Fnflow_kept_string__awaitfor.n');
    _n = x;
  }
}

Future<void> flow_kept_string__awaitfor() async {
  p('fixture.dart:506:14 flow_kept_string__awaitfor');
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
    p('fixture.dart:525:15 Fnctrl_2__await.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:529:7 Fnctrl_2__await.n');
    _n = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:535:14 ctxAwaitSC');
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
  p('fixture.dart:548:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fnctrl_2__then {
  String? _n;
  String? get n {
    p('fixture.dart:556:15 Fnctrl_2__then.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:560:7 Fnctrl_2__then.n');
    _n = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:566:14 ctxThenSC');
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
  p('fixture.dart:579:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fnctrl_2__listen {
  String? _n;
  String? get n {
    p('fixture.dart:588:15 Fnctrl_2__listen.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:592:7 Fnctrl_2__listen.n');
    _n = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:598:14 ctxListenSC');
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
  p('fixture.dart:611:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fnctrl_2__awaitfor {
  String? _n;
  String? get n {
    p('fixture.dart:624:15 Fnctrl_2__awaitfor.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:628:7 Fnctrl_2__awaitfor.n');
    _n = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:634:14 ctrl_2__awaitfor');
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
