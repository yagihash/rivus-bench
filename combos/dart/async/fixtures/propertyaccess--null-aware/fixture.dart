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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gxflow_null_aware_field__awaitfor {
  final int _v;
  Gxflow_null_aware_field__awaitfor(this._v);
  int get v {
    p('fixture.dart:110:11 Gxflow_null_aware_field__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:114:11 Gxflow_null_aware_field__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_field__awaitfor() async {
  p('fixture.dart:120:14 flow_null_aware_field__awaitfor');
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
    p('fixture.dart:138:11 Gxflow_null_aware_cond__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:142:11 Gxflow_null_aware_cond__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:148:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__await(a);
  final Gxflow_null_aware_cond__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:159:14 flow_null_aware_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Gxflow_null_aware_cond__then {
  final int _v;
  Gxflow_null_aware_cond__then(this._v);
  int get v {
    p('fixture.dart:168:11 Gxflow_null_aware_cond__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:172:11 Gxflow_null_aware_cond__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:178:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__then(a);
  final Gxflow_null_aware_cond__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:189:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Gxflow_null_aware_cond__listen {
  final int _v;
  Gxflow_null_aware_cond__listen(this._v);
  int get v {
    p('fixture.dart:199:11 Gxflow_null_aware_cond__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:203:11 Gxflow_null_aware_cond__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__listen(a);
  final Gxflow_null_aware_cond__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:220:14 flow_null_aware_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gxflow_null_aware_cond__awaitfor {
  final int _v;
  Gxflow_null_aware_cond__awaitfor(this._v);
  int get v {
    p('fixture.dart:234:11 Gxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:238:11 Gxflow_null_aware_cond__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:244:14 flow_null_aware_cond__awaitfor');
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
    p('fixture.dart:262:11 Gxctrl_1__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:266:11 Gxctrl_1__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:272:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__await(a);
  final Gxctrl_1__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:283:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Gxctrl_1__then {
  final int _v;
  Gxctrl_1__then(this._v);
  int get v {
    p('fixture.dart:292:11 Gxctrl_1__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:296:11 Gxctrl_1__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:302:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__then(a);
  final Gxctrl_1__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:313:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Gxctrl_1__listen {
  final int _v;
  Gxctrl_1__listen(this._v);
  int get v {
    p('fixture.dart:323:11 Gxctrl_1__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:327:11 Gxctrl_1__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:333:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__listen(a);
  final Gxctrl_1__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:344:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gxctrl_1__awaitfor {
  final int _v;
  Gxctrl_1__awaitfor(this._v);
  int get v {
    p('fixture.dart:358:11 Gxctrl_1__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:362:11 Gxctrl_1__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:368:14 ctrl_1__awaitfor');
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
    p('fixture.dart:386:14 Gxflow_null_aware_field_string__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:390:14 Gxflow_null_aware_field_string__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:396:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__await(a);
  final Gxflow_null_aware_field_string__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__await() async {
  p('fixture.dart:407:14 flow_null_aware_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Gxflow_null_aware_field_string__then {
  final String _v;
  Gxflow_null_aware_field_string__then(this._v);
  String get v {
    p('fixture.dart:416:14 Gxflow_null_aware_field_string__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:420:14 Gxflow_null_aware_field_string__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:426:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__then(a);
  final Gxflow_null_aware_field_string__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__then() async {
  p('fixture.dart:437:14 flow_null_aware_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Gxflow_null_aware_field_string__listen {
  final String _v;
  Gxflow_null_aware_field_string__listen(this._v);
  String get v {
    p('fixture.dart:447:14 Gxflow_null_aware_field_string__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:451:14 Gxflow_null_aware_field_string__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:457:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__listen(a);
  final Gxflow_null_aware_field_string__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__listen() async {
  p('fixture.dart:468:14 flow_null_aware_field_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gxflow_null_aware_field_string__awaitfor {
  final String _v;
  Gxflow_null_aware_field_string__awaitfor(this._v);
  String get v {
    p('fixture.dart:482:14 Gxflow_null_aware_field_string__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:486:14 Gxflow_null_aware_field_string__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_field_string__awaitfor() async {
  p('fixture.dart:492:14 flow_null_aware_field_string__awaitfor');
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
    p('fixture.dart:510:14 Gxctrl_2__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:514:14 Gxctrl_2__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:520:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__await(a);
  final Gxctrl_2__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:531:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Gxctrl_2__then {
  final String _v;
  Gxctrl_2__then(this._v);
  String get v {
    p('fixture.dart:540:14 Gxctrl_2__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:544:14 Gxctrl_2__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:550:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__then(a);
  final Gxctrl_2__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:561:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Gxctrl_2__listen {
  final String _v;
  Gxctrl_2__listen(this._v);
  String get v {
    p('fixture.dart:571:14 Gxctrl_2__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:575:14 Gxctrl_2__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:581:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__listen(a);
  final Gxctrl_2__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:592:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gxctrl_2__awaitfor {
  final String _v;
  Gxctrl_2__awaitfor(this._v);
  String get v {
    p('fixture.dart:606:14 Gxctrl_2__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:610:14 Gxctrl_2__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:616:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__await': flow_null_aware_field__await, 'flow_null_aware_field__then': flow_null_aware_field__then, 'flow_null_aware_field__listen': flow_null_aware_field__listen, 'flow_null_aware_field__awaitfor': flow_null_aware_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_null_aware_field_string__await': flow_null_aware_field_string__await, 'flow_null_aware_field_string__then': flow_null_aware_field_string__then, 'flow_null_aware_field_string__listen': flow_null_aware_field_string__listen, 'flow_null_aware_field_string__awaitfor': flow_null_aware_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
