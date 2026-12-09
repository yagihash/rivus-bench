import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__await {
  final int _v;
  Gxflow_getter_field__await(this._v);
  int get v {
    p('fixture.dart:14:11 Gxflow_getter_field__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:18:11 Gxflow_getter_field__await.w');
    return _v + _v;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:13 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__await(a).v;
  final y = Gxflow_getter_field__await(b).w;
  return x + y;
}

Future<void> flow_getter_field__await() async {
  p('fixture.dart:34:14 flow_getter_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__then {
  final int _v;
  Gxflow_getter_field__then(this._v);
  int get v {
    p('fixture.dart:44:11 Gxflow_getter_field__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:48:11 Gxflow_getter_field__then.w');
    return _v + _v;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:13 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__then(a).v;
  final y = Gxflow_getter_field__then(b).w;
  return x + y;
}

Future<void> flow_getter_field__then() async {
  p('fixture.dart:64:14 flow_getter_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Gxflow_getter_field__listen {
  final int _v;
  Gxflow_getter_field__listen(this._v);
  int get v {
    p('fixture.dart:75:11 Gxflow_getter_field__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:79:11 Gxflow_getter_field__listen.w');
    return _v + _v;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:85:13 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__listen(a).v;
  final y = Gxflow_getter_field__listen(b).w;
  return x + y;
}

Future<void> flow_getter_field__listen() async {
  p('fixture.dart:95:14 flow_getter_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxflow_getter_field__awaitfor {
  final int _v;
  Gxflow_getter_field__awaitfor(this._v);
  int get v {
    p('fixture.dart:115:11 Gxflow_getter_field__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:119:11 Gxflow_getter_field__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_getter_field__awaitfor() async {
  p('fixture.dart:125:14 flow_getter_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__awaitfor(a).v;
    final y = Gxflow_getter_field__awaitfor(b).w;
    ctxGot = x + y;
  }
  sink(ctxGot);
}

class Gxctrl_1__await {
  final int _v;
  Gxctrl_1__await(this._v);
  int get v {
    p('fixture.dart:144:11 Gxctrl_1__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:148:11 Gxctrl_1__await.w');
    return _v + _v;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__await(a).v;
  final y = Gxctrl_1__await(b).w;
  return x + y;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:164:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__then {
  final int _v;
  Gxctrl_1__then(this._v);
  int get v {
    p('fixture.dart:174:11 Gxctrl_1__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:178:11 Gxctrl_1__then.w');
    return _v + _v;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__then(a).v;
  final y = Gxctrl_1__then(b).w;
  return x + y;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:194:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Gxctrl_1__listen {
  final int _v;
  Gxctrl_1__listen(this._v);
  int get v {
    p('fixture.dart:205:11 Gxctrl_1__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:209:11 Gxctrl_1__listen.w');
    return _v + _v;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__listen(a).v;
  final y = Gxctrl_1__listen(b).w;
  return x + y;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Gxctrl_1__awaitfor {
  final int _v;
  Gxctrl_1__awaitfor(this._v);
  int get v {
    p('fixture.dart:245:11 Gxctrl_1__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:249:11 Gxctrl_1__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:255:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__awaitfor(a).v;
    final y = Gxctrl_1__awaitfor(b).w;
    ctxGot = x + y;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__await': flow_getter_field__await, 'flow_getter_field__then': flow_getter_field__then, 'flow_getter_field__listen': flow_getter_field__listen, 'flow_getter_field__awaitfor': flow_getter_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
