import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_section_field__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__await? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_section_field__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_section_field__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_section_field__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_section_field__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_section_field__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_section_field__await.call');
    return a;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:42:14 ctxAwaitE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__await()
    ..f = a
    ..v = b;
  final Fxflow_section_field__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__await() async {
  p('fixture.dart:58:14 flow_section_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Fxflow_section_field__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__then? next;
  int get v {
    p('fixture.dart:69:11 Fxflow_section_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:73:7 Fxflow_section_field__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:77:8 Fxflow_section_field__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:81:7 Fxflow_section_field__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:85:7 Fxflow_section_field__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:89:7 Fxflow_section_field__then.call');
    return a;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:95:14 ctxThenE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__then()
    ..f = a
    ..v = b;
  final Fxflow_section_field__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__then() async {
  p('fixture.dart:111:14 flow_section_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Fxflow_section_field__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__listen? next;
  int get v {
    p('fixture.dart:123:11 Fxflow_section_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:127:7 Fxflow_section_field__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:131:8 Fxflow_section_field__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:135:7 Fxflow_section_field__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:139:7 Fxflow_section_field__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:143:7 Fxflow_section_field__listen.call');
    return a;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:149:14 ctxListenE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__listen()
    ..f = a
    ..v = b;
  final Fxflow_section_field__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_section_field__listen() async {
  p('fixture.dart:165:14 flow_section_field__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_section_field__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__awaitfor? next;
  int get v {
    p('fixture.dart:181:11 Fxflow_section_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:185:7 Fxflow_section_field__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:189:8 Fxflow_section_field__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:193:7 Fxflow_section_field__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:197:7 Fxflow_section_field__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:201:7 Fxflow_section_field__awaitfor.call');
    return a;
  }
}

Future<void> flow_section_field__awaitfor() async {
  p('fixture.dart:207:14 flow_section_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_section_field__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxflow_null_aware_cond__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__await? next;
  int get v {
    p('fixture.dart:232:11 Fxflow_null_aware_cond__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:236:7 Fxflow_null_aware_cond__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:240:8 Fxflow_null_aware_cond__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:244:7 Fxflow_null_aware_cond__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:248:7 Fxflow_null_aware_cond__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:252:7 Fxflow_null_aware_cond__await.call');
    return a;
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:258:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__await()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:274:14 flow_null_aware_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Fxflow_null_aware_cond__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__then? next;
  int get v {
    p('fixture.dart:285:11 Fxflow_null_aware_cond__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:289:7 Fxflow_null_aware_cond__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:293:8 Fxflow_null_aware_cond__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:297:7 Fxflow_null_aware_cond__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:301:7 Fxflow_null_aware_cond__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:305:7 Fxflow_null_aware_cond__then.call');
    return a;
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:311:14 ctxThenI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__then()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:327:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Fxflow_null_aware_cond__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__listen? next;
  int get v {
    p('fixture.dart:339:11 Fxflow_null_aware_cond__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:343:7 Fxflow_null_aware_cond__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:347:8 Fxflow_null_aware_cond__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:351:7 Fxflow_null_aware_cond__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:355:7 Fxflow_null_aware_cond__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:359:7 Fxflow_null_aware_cond__listen.call');
    return a;
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:365:14 ctxListenI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__listen()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:381:14 flow_null_aware_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_null_aware_cond__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__awaitfor? next;
  int get v {
    p('fixture.dart:397:11 Fxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:401:7 Fxflow_null_aware_cond__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:405:8 Fxflow_null_aware_cond__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:409:7 Fxflow_null_aware_cond__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:413:7 Fxflow_null_aware_cond__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:417:7 Fxflow_null_aware_cond__awaitfor.call');
    return a;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:423:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxctrl_1__await {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__await? next;
  int get v {
    p('fixture.dart:448:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:452:7 Fxctrl_1__await.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:456:8 Fxctrl_1__await.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:460:7 Fxctrl_1__await.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:464:7 Fxctrl_1__await.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:468:7 Fxctrl_1__await.call');
    return a;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:474:14 ctxAwaitC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__await()
    ..f = a
    ..v = b;
  final Fxctrl_1__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:490:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Fxctrl_1__then {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__then? next;
  int get v {
    p('fixture.dart:501:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:505:7 Fxctrl_1__then.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:509:8 Fxctrl_1__then.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:513:7 Fxctrl_1__then.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:517:7 Fxctrl_1__then.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:521:7 Fxctrl_1__then.call');
    return a;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:527:14 ctxThenC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__then()
    ..f = a
    ..v = b;
  final Fxctrl_1__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:543:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Fxctrl_1__listen {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__listen? next;
  int get v {
    p('fixture.dart:555:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:559:7 Fxctrl_1__listen.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:563:8 Fxctrl_1__listen.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:567:7 Fxctrl_1__listen.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:571:7 Fxctrl_1__listen.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:575:7 Fxctrl_1__listen.call');
    return a;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:581:14 ctxListenC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__listen()
    ..f = a
    ..v = b;
  final Fxctrl_1__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:597:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__awaitfor? next;
  int get v {
    p('fixture.dart:613:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:617:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:621:8 Fxctrl_1__awaitfor.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:625:7 Fxctrl_1__awaitfor.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:629:7 Fxctrl_1__awaitfor.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:633:7 Fxctrl_1__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:639:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__awaitfor()
      ..f = a
      ..v = b;
    final Fxctrl_1__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sink(r);
  }
}

class Fxflow_section_field_string__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__await? next;
  String get v {
    p('fixture.dart:664:14 Fxflow_section_field_string__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:668:7 Fxflow_section_field_string__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:672:8 Fxflow_section_field_string__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:676:10 Fxflow_section_field_string__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:680:10 Fxflow_section_field_string__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:684:10 Fxflow_section_field_string__await.call');
    return a;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:690:14 ctxAwaitSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__await()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__await() async {
  p('fixture.dart:706:14 flow_section_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Fxflow_section_field_string__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__then? next;
  String get v {
    p('fixture.dart:717:14 Fxflow_section_field_string__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:721:7 Fxflow_section_field_string__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:725:8 Fxflow_section_field_string__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:729:10 Fxflow_section_field_string__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:733:10 Fxflow_section_field_string__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:737:10 Fxflow_section_field_string__then.call');
    return a;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:743:14 ctxThenSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__then()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__then() async {
  p('fixture.dart:759:14 flow_section_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Fxflow_section_field_string__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__listen? next;
  String get v {
    p('fixture.dart:771:14 Fxflow_section_field_string__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:775:7 Fxflow_section_field_string__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:779:8 Fxflow_section_field_string__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:783:10 Fxflow_section_field_string__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:787:10 Fxflow_section_field_string__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:791:10 Fxflow_section_field_string__listen.call');
    return a;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:797:14 ctxListenSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__listen()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__listen() async {
  p('fixture.dart:813:14 flow_section_field_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxflow_section_field_string__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__awaitfor? next;
  String get v {
    p('fixture.dart:829:14 Fxflow_section_field_string__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:833:7 Fxflow_section_field_string__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:837:8 Fxflow_section_field_string__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:841:10 Fxflow_section_field_string__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:845:10 Fxflow_section_field_string__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:849:10 Fxflow_section_field_string__awaitfor.call');
    return a;
  }
}

Future<void> flow_section_field_string__awaitfor() async {
  p('fixture.dart:855:14 flow_section_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__awaitfor()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

class Fxctrl_2__await {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__await? next;
  String get v {
    p('fixture.dart:880:14 Fxctrl_2__await.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:884:7 Fxctrl_2__await.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:888:8 Fxctrl_2__await.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:892:10 Fxctrl_2__await.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:896:10 Fxctrl_2__await.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:900:10 Fxctrl_2__await.call');
    return a;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:906:14 ctxAwaitSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__await()
    ..f = a
    ..v = b;
  final Fxctrl_2__await? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:922:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Fxctrl_2__then {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__then? next;
  String get v {
    p('fixture.dart:933:14 Fxctrl_2__then.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:937:7 Fxctrl_2__then.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:941:8 Fxctrl_2__then.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:945:10 Fxctrl_2__then.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:949:10 Fxctrl_2__then.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:953:10 Fxctrl_2__then.call');
    return a;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:959:14 ctxThenSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__then()
    ..f = a
    ..v = b;
  final Fxctrl_2__then? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:975:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Fxctrl_2__listen {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__listen? next;
  String get v {
    p('fixture.dart:987:14 Fxctrl_2__listen.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:991:7 Fxctrl_2__listen.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:995:8 Fxctrl_2__listen.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:999:10 Fxctrl_2__listen.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1003:10 Fxctrl_2__listen.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1007:10 Fxctrl_2__listen.call');
    return a;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:1013:14 ctxListenSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__listen()
    ..f = a
    ..v = b;
  final Fxctrl_2__listen? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:1029:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Fxctrl_2__awaitfor {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__awaitfor? next;
  String get v {
    p('fixture.dart:1045:14 Fxctrl_2__awaitfor.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1049:7 Fxctrl_2__awaitfor.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1053:8 Fxctrl_2__awaitfor.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1057:10 Fxctrl_2__awaitfor.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1061:10 Fxctrl_2__awaitfor.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1065:10 Fxctrl_2__awaitfor.call');
    return a;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:1071:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__awaitfor()
      ..f = a
      ..v = b;
    final Fxctrl_2__awaitfor? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__await': flow_section_field__await, 'flow_section_field__then': flow_section_field__then, 'flow_section_field__listen': flow_section_field__listen, 'flow_section_field__awaitfor': flow_section_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_section_field_string__await': flow_section_field_string__await, 'flow_section_field_string__then': flow_section_field_string__then, 'flow_section_field_string__listen': flow_section_field_string__listen, 'flow_section_field_string__awaitfor': flow_section_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
