import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__await {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:15:11 Fxflow_prefixed_field__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_prefixed_field__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:23:18 Fxflow_prefixed_field__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:27:14 Fxflow_prefixed_field__await.s');
    _s = x;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:33:13 ctxAwaitE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__await();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__await.s;
  return x + y + z;
}

Future<void> flow_prefixed_field__await() async {
  p('fixture.dart:49:14 flow_prefixed_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:60:11 Fxflow_prefixed_field__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:64:7 Fxflow_prefixed_field__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:68:18 Fxflow_prefixed_field__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:72:14 Fxflow_prefixed_field__then.s');
    _s = x;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:78:13 ctxThenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__then();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__then.s;
  return x + y + z;
}

Future<void> flow_prefixed_field__then() async {
  p('fixture.dart:94:14 flow_prefixed_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fxflow_prefixed_field__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:106:11 Fxflow_prefixed_field__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:110:7 Fxflow_prefixed_field__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:114:18 Fxflow_prefixed_field__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:118:14 Fxflow_prefixed_field__listen.s');
    _s = x;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:124:13 ctxListenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__listen();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__listen.s;
  return x + y + z;
}

Future<void> flow_prefixed_field__listen() async {
  p('fixture.dart:140:14 flow_prefixed_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:145:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxflow_prefixed_field__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:161:11 Fxflow_prefixed_field__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:165:7 Fxflow_prefixed_field__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:169:18 Fxflow_prefixed_field__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:173:14 Fxflow_prefixed_field__awaitfor.s');
    _s = x;
  }
}

Future<void> flow_prefixed_field__awaitfor() async {
  p('fixture.dart:179:14 flow_prefixed_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__awaitfor();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__awaitfor.s;
    ctxGot = x + y + z;
  }
  sink(ctxGot);
}

class Fxctrl_1__await {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:205:11 Fxctrl_1__await.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:209:7 Fxctrl_1__await.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:213:18 Fxctrl_1__await.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:217:14 Fxctrl_1__await.s');
    _s = x;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:223:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__await();
  o.f = a;
  o.v = b;
  Fxctrl_1__await.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__await.s;
  return x + y + z;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:239:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__then {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:250:11 Fxctrl_1__then.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:254:7 Fxctrl_1__then.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:258:18 Fxctrl_1__then.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:262:14 Fxctrl_1__then.s');
    _s = x;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:268:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__then();
  o.f = a;
  o.v = b;
  Fxctrl_1__then.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__then.s;
  return x + y + z;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:284:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fxctrl_1__listen {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:296:11 Fxctrl_1__listen.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:300:7 Fxctrl_1__listen.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:304:18 Fxctrl_1__listen.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:308:14 Fxctrl_1__listen.s');
    _s = x;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:314:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__listen();
  o.f = a;
  o.v = b;
  Fxctrl_1__listen.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__listen.s;
  return x + y + z;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:330:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:335:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Fxctrl_1__awaitfor {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:351:11 Fxctrl_1__awaitfor.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:355:7 Fxctrl_1__awaitfor.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:359:18 Fxctrl_1__awaitfor.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:363:14 Fxctrl_1__awaitfor.s');
    _s = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:369:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__awaitfor();
    o.f = a;
    o.v = b;
    Fxctrl_1__awaitfor.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__awaitfor.s;
    ctxGot = x + y + z;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__await': flow_prefixed_field__await, 'flow_prefixed_field__then': flow_prefixed_field__then, 'flow_prefixed_field__listen': flow_prefixed_field__listen, 'flow_prefixed_field__awaitfor': flow_prefixed_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
