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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:13 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__await(a);
  final Gxflow_null_aware_field__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__await() async {
  p('fixture.dart:35:14 flow_null_aware_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__then {
  final int _v;
  Gxflow_null_aware_field__then(this._v);
  int get v {
    p('fixture.dart:45:11 Gxflow_null_aware_field__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:49:11 Gxflow_null_aware_field__then.w');
    return _v + _v;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__then(a);
  final Gxflow_null_aware_field__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__then() async {
  p('fixture.dart:66:14 flow_null_aware_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Gxflow_null_aware_field__listen {
  final int _v;
  Gxflow_null_aware_field__listen(this._v);
  int get v {
    p('fixture.dart:77:11 Gxflow_null_aware_field__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:81:11 Gxflow_null_aware_field__listen.w');
    return _v + _v;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:87:13 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__listen(a);
  final Gxflow_null_aware_field__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__listen() async {
  p('fixture.dart:98:14 flow_null_aware_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:103:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxflow_null_aware_field__listen_async {
  final int _v;
  Gxflow_null_aware_field__listen_async(this._v);
  int get v {
    p('fixture.dart:118:11 Gxflow_null_aware_field__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:122:11 Gxflow_null_aware_field__listen_async.w');
    return _v + _v;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:128:13 ctxListenAE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__listen_async(a);
  final Gxflow_null_aware_field__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__listen_async() async {
  p('fixture.dart:139:14 flow_null_aware_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:144:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxflow_null_aware_field__awaitfor {
  final int _v;
  Gxflow_null_aware_field__awaitfor(this._v);
  int get v {
    p('fixture.dart:159:11 Gxflow_null_aware_field__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:163:11 Gxflow_null_aware_field__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_field__awaitfor() async {
  p('fixture.dart:169:14 flow_null_aware_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__awaitfor(a);
    final Gxflow_null_aware_field__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

class Gxflow_null_aware_cond__await {
  final int _v;
  Gxflow_null_aware_cond__await(this._v);
  int get v {
    p('fixture.dart:189:11 Gxflow_null_aware_cond__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:193:11 Gxflow_null_aware_cond__await.w');
    return _v + _v;
  }
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:199:13 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__await(a);
  final Gxflow_null_aware_cond__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__await() async {
  p('fixture.dart:210:14 flow_null_aware_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__then {
  final int _v;
  Gxflow_null_aware_cond__then(this._v);
  int get v {
    p('fixture.dart:220:11 Gxflow_null_aware_cond__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:224:11 Gxflow_null_aware_cond__then.w');
    return _v + _v;
  }
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:230:13 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__then(a);
  final Gxflow_null_aware_cond__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__then() async {
  p('fixture.dart:241:14 flow_null_aware_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Gxflow_null_aware_cond__listen {
  final int _v;
  Gxflow_null_aware_cond__listen(this._v);
  int get v {
    p('fixture.dart:252:11 Gxflow_null_aware_cond__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:256:11 Gxflow_null_aware_cond__listen.w');
    return _v + _v;
  }
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:262:13 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__listen(a);
  final Gxflow_null_aware_cond__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__listen() async {
  p('fixture.dart:273:14 flow_null_aware_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:278:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxflow_null_aware_cond__listen_async {
  final int _v;
  Gxflow_null_aware_cond__listen_async(this._v);
  int get v {
    p('fixture.dart:293:11 Gxflow_null_aware_cond__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:297:11 Gxflow_null_aware_cond__listen_async.w');
    return _v + _v;
  }
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:303:13 ctxListenAI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__listen_async(a);
  final Gxflow_null_aware_cond__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__listen_async() async {
  p('fixture.dart:314:14 flow_null_aware_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:319:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxflow_null_aware_cond__awaitfor {
  final int _v;
  Gxflow_null_aware_cond__awaitfor(this._v);
  int get v {
    p('fixture.dart:334:11 Gxflow_null_aware_cond__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:338:11 Gxflow_null_aware_cond__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_null_aware_cond__awaitfor() async {
  p('fixture.dart:344:14 flow_null_aware_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__awaitfor(a);
    final Gxflow_null_aware_cond__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

class Gxctrl_1__await {
  final int _v;
  Gxctrl_1__await(this._v);
  int get v {
    p('fixture.dart:364:11 Gxctrl_1__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:368:11 Gxctrl_1__await.w');
    return _v + _v;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:374:13 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__await(a);
  final Gxctrl_1__await? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:385:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__then {
  final int _v;
  Gxctrl_1__then(this._v);
  int get v {
    p('fixture.dart:395:11 Gxctrl_1__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:399:11 Gxctrl_1__then.w');
    return _v + _v;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:405:13 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__then(a);
  final Gxctrl_1__then? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:416:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Gxctrl_1__listen {
  final int _v;
  Gxctrl_1__listen(this._v);
  int get v {
    p('fixture.dart:427:11 Gxctrl_1__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:431:11 Gxctrl_1__listen.w');
    return _v + _v;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:437:13 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__listen(a);
  final Gxctrl_1__listen? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:448:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:453:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxctrl_1__listen_async {
  final int _v;
  Gxctrl_1__listen_async(this._v);
  int get v {
    p('fixture.dart:468:11 Gxctrl_1__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:472:11 Gxctrl_1__listen_async.w');
    return _v + _v;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:478:13 ctxListenAC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__listen_async(a);
  final Gxctrl_1__listen_async? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:489:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:494:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxctrl_1__awaitfor {
  final int _v;
  Gxctrl_1__awaitfor(this._v);
  int get v {
    p('fixture.dart:509:11 Gxctrl_1__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:513:11 Gxctrl_1__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:519:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__awaitfor(a);
    final Gxctrl_1__awaitfor? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    ctxGot = r ?? 0;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__await': flow_null_aware_field__await, 'flow_null_aware_field__then': flow_null_aware_field__then, 'flow_null_aware_field__listen': flow_null_aware_field__listen, 'flow_null_aware_field__listen_async': flow_null_aware_field__listen_async, 'flow_null_aware_field__awaitfor': flow_null_aware_field__awaitfor, 'flow_null_aware_cond__await': flow_null_aware_cond__await, 'flow_null_aware_cond__then': flow_null_aware_cond__then, 'flow_null_aware_cond__listen': flow_null_aware_cond__listen, 'flow_null_aware_cond__listen_async': flow_null_aware_cond__listen_async, 'flow_null_aware_cond__awaitfor': flow_null_aware_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
