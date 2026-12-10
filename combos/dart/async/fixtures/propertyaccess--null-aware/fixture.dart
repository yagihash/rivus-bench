import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field__await {
  final int _v;
  Gxflow_null_aware_field__await(this._v);
  int get v {
    p('fixture.dart:14:11 Gxflow_null_aware_field__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:18:11 Gxflow_null_aware_field__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__await(a);
  final Gxflow_null_aware_field__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__await() async {
  p('fixture.dart:35:14 flow_null_aware_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Gxflow_null_aware_field__then {
  final int _v;
  Gxflow_null_aware_field__then(this._v);
  int get v {
    p('fixture.dart:44:11 Gxflow_null_aware_field__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:48:11 Gxflow_null_aware_field__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__then(a);
  final Gxflow_null_aware_field__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__then() async {
  p('fixture.dart:65:14 flow_null_aware_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Gxflow_null_aware_field__listen {
  final int _v;
  Gxflow_null_aware_field__listen(this._v);
  int get v {
    p('fixture.dart:75:11 Gxflow_null_aware_field__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:79:11 Gxflow_null_aware_field__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:85:14 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__listen(a);
  final Gxflow_null_aware_field__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__listen() async {
  p('fixture.dart:96:14 flow_null_aware_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:101:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_field__listen_async {
  final int _v;
  Gxflow_null_aware_field__listen_async(this._v);
  int get v {
    p('fixture.dart:115:11 Gxflow_null_aware_field__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:119:11 Gxflow_null_aware_field__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:125:14 ctxListenAE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__listen_async(a);
  final Gxflow_null_aware_field__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__listen_async() async {
  p('fixture.dart:136:14 flow_null_aware_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:141:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_field__awaitfor {
  final int _v;
  Gxflow_null_aware_field__awaitfor(this._v);
  int get v {
    p('fixture.dart:155:11 Gxflow_null_aware_field__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:159:11 Gxflow_null_aware_field__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_field__awaitfor() async {
  p('fixture.dart:165:14 flow_null_aware_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__awaitfor(a);
    final Gxflow_null_aware_field__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class Gxflow_null_aware_cond__await {
  final int _v;
  Gxflow_null_aware_cond__await(this._v);
  int get v {
    p('fixture.dart:183:11 Gxflow_null_aware_cond__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:187:11 Gxflow_null_aware_cond__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:193:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__await(a);
  final Gxflow_null_aware_cond__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:204:14 flow_null_aware_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Gxflow_null_aware_cond__then {
  final int _v;
  Gxflow_null_aware_cond__then(this._v);
  int get v {
    p('fixture.dart:213:11 Gxflow_null_aware_cond__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:217:11 Gxflow_null_aware_cond__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:223:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__then(a);
  final Gxflow_null_aware_cond__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:234:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Gxflow_null_aware_cond__listen {
  final int _v;
  Gxflow_null_aware_cond__listen(this._v);
  int get v {
    p('fixture.dart:244:11 Gxflow_null_aware_cond__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:248:11 Gxflow_null_aware_cond__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:254:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__listen(a);
  final Gxflow_null_aware_cond__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:265:14 flow_null_aware_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:270:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_cond__listen_async {
  final int _v;
  Gxflow_null_aware_cond__listen_async(this._v);
  int get v {
    p('fixture.dart:284:11 Gxflow_null_aware_cond__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:288:11 Gxflow_null_aware_cond__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:294:14 ctxListenAI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__listen_async(a);
  final Gxflow_null_aware_cond__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:305:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:310:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_cond__awaitfor {
  final int _v;
  Gxflow_null_aware_cond__awaitfor(this._v);
  int get v {
    p('fixture.dart:324:11 Gxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:328:11 Gxflow_null_aware_cond__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:334:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__awaitfor(a);
    final Gxflow_null_aware_cond__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class Gxctrl_1__await {
  final int _v;
  Gxctrl_1__await(this._v);
  int get v {
    p('fixture.dart:352:11 Gxctrl_1__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:356:11 Gxctrl_1__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:362:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__await(a);
  final Gxctrl_1__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:373:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Gxctrl_1__then {
  final int _v;
  Gxctrl_1__then(this._v);
  int get v {
    p('fixture.dart:382:11 Gxctrl_1__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:386:11 Gxctrl_1__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:392:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__then(a);
  final Gxctrl_1__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:403:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Gxctrl_1__listen {
  final int _v;
  Gxctrl_1__listen(this._v);
  int get v {
    p('fixture.dart:413:11 Gxctrl_1__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:417:11 Gxctrl_1__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:423:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__listen(a);
  final Gxctrl_1__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:434:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:439:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxctrl_1__listen_async {
  final int _v;
  Gxctrl_1__listen_async(this._v);
  int get v {
    p('fixture.dart:453:11 Gxctrl_1__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:457:11 Gxctrl_1__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:463:14 ctxListenAC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__listen_async(a);
  final Gxctrl_1__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:474:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:479:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxctrl_1__awaitfor {
  final int _v;
  Gxctrl_1__awaitfor(this._v);
  int get v {
    p('fixture.dart:493:11 Gxctrl_1__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:497:11 Gxctrl_1__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:503:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__awaitfor(a);
    final Gxctrl_1__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class Gxflow_null_aware_field_string__await {
  final String _v;
  Gxflow_null_aware_field_string__await(this._v);
  String get v {
    p('fixture.dart:521:14 Gxflow_null_aware_field_string__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:525:14 Gxflow_null_aware_field_string__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:531:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__await(a);
  final Gxflow_null_aware_field_string__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__await() async {
  p('fixture.dart:542:14 flow_null_aware_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Gxflow_null_aware_field_string__then {
  final String _v;
  Gxflow_null_aware_field_string__then(this._v);
  String get v {
    p('fixture.dart:551:14 Gxflow_null_aware_field_string__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:555:14 Gxflow_null_aware_field_string__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:561:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__then(a);
  final Gxflow_null_aware_field_string__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__then() async {
  p('fixture.dart:572:14 flow_null_aware_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Gxflow_null_aware_field_string__listen {
  final String _v;
  Gxflow_null_aware_field_string__listen(this._v);
  String get v {
    p('fixture.dart:582:14 Gxflow_null_aware_field_string__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:586:14 Gxflow_null_aware_field_string__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:592:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__listen(a);
  final Gxflow_null_aware_field_string__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__listen() async {
  p('fixture.dart:603:14 flow_null_aware_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:608:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_field_string__listen_async {
  final String _v;
  Gxflow_null_aware_field_string__listen_async(this._v);
  String get v {
    p('fixture.dart:622:14 Gxflow_null_aware_field_string__listen_async.v');
    return _v;
  }
  String get w {
    p('fixture.dart:626:14 Gxflow_null_aware_field_string__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:632:14 ctxListenASE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__listen_async(a);
  final Gxflow_null_aware_field_string__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__listen_async() async {
  p('fixture.dart:643:14 flow_null_aware_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:648:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_null_aware_field_string__awaitfor {
  final String _v;
  Gxflow_null_aware_field_string__awaitfor(this._v);
  String get v {
    p('fixture.dart:662:14 Gxflow_null_aware_field_string__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:666:14 Gxflow_null_aware_field_string__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_field_string__awaitfor() async {
  p('fixture.dart:672:14 flow_null_aware_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__awaitfor(a);
    final Gxflow_null_aware_field_string__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

class Gxctrl_2__await {
  final String _v;
  Gxctrl_2__await(this._v);
  String get v {
    p('fixture.dart:690:14 Gxctrl_2__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:694:14 Gxctrl_2__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:700:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__await(a);
  final Gxctrl_2__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:711:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Gxctrl_2__then {
  final String _v;
  Gxctrl_2__then(this._v);
  String get v {
    p('fixture.dart:720:14 Gxctrl_2__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:724:14 Gxctrl_2__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:730:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__then(a);
  final Gxctrl_2__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:741:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Gxctrl_2__listen {
  final String _v;
  Gxctrl_2__listen(this._v);
  String get v {
    p('fixture.dart:751:14 Gxctrl_2__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:755:14 Gxctrl_2__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:761:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__listen(a);
  final Gxctrl_2__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:772:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:777:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxctrl_2__listen_async {
  final String _v;
  Gxctrl_2__listen_async(this._v);
  String get v {
    p('fixture.dart:791:14 Gxctrl_2__listen_async.v');
    return _v;
  }
  String get w {
    p('fixture.dart:795:14 Gxctrl_2__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:801:14 ctxListenASC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__listen_async(a);
  final Gxctrl_2__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:812:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:817:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxctrl_2__awaitfor {
  final String _v;
  Gxctrl_2__awaitfor(this._v);
  String get v {
    p('fixture.dart:831:14 Gxctrl_2__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:835:14 Gxctrl_2__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:841:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__awaitfor(a);
    final Gxctrl_2__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__await': flow_null_aware_field__await, 'flow_null_aware_field__then': flow_null_aware_field__then, 'flow_null_aware_field__listen': flow_null_aware_field__listen, 'flow_null_aware_field__listen_async': flow_null_aware_field__listen_async, 'flow_null_aware_field__awaitfor': flow_null_aware_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_null_aware_field_string__await': flow_null_aware_field_string__await, 'flow_null_aware_field_string__then': flow_null_aware_field_string__then, 'flow_null_aware_field_string__listen': flow_null_aware_field_string__listen, 'flow_null_aware_field_string__listen_async': flow_null_aware_field_string__listen_async, 'flow_null_aware_field_string__awaitfor': flow_null_aware_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
