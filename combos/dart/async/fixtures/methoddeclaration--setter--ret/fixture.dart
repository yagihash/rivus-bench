import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__await {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:13:7 Stflow_setter_arg_field__await.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:17:11 Stflow_setter_arg_field__await.s');
    return _s;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__await();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__await() async {
  p('fixture.dart:33:14 flow_setter_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__then {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:42:7 Stflow_setter_arg_field__then.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:46:11 Stflow_setter_arg_field__then.s');
    return _s;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__then();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__then() async {
  p('fixture.dart:62:14 flow_setter_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Stflow_setter_arg_field__listen {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:72:7 Stflow_setter_arg_field__listen.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:76:11 Stflow_setter_arg_field__listen.s');
    return _s;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:82:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__listen();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__listen() async {
  p('fixture.dart:92:14 flow_setter_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Stflow_setter_arg_field__listen_async {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:111:7 Stflow_setter_arg_field__listen_async.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:115:11 Stflow_setter_arg_field__listen_async.s');
    return _s;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:121:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__listen_async();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__listen_async() async {
  p('fixture.dart:131:14 flow_setter_arg_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:136:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Stflow_setter_arg_field__awaitfor {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:150:7 Stflow_setter_arg_field__awaitfor.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:154:11 Stflow_setter_arg_field__awaitfor.s');
    return _s;
  }
}

Future<void> flow_setter_arg_field__awaitfor() async {
  p('fixture.dart:160:14 flow_setter_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__awaitfor();
    o.s = a;
    final r = o.s;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Stctrl_1__await {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:178:7 Stctrl_1__await.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:182:11 Stctrl_1__await.s');
    return _s;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:188:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__await();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Stctrl_1__then {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:207:7 Stctrl_1__then.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:211:11 Stctrl_1__then.s');
    return _s;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:217:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__then();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Stctrl_1__listen {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:237:7 Stctrl_1__listen.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:241:11 Stctrl_1__listen.s');
    return _s;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:247:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__listen();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Stctrl_1__listen_async {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:276:7 Stctrl_1__listen_async.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:280:11 Stctrl_1__listen_async.s');
    return _s;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:286:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__listen_async();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Stctrl_1__awaitfor {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:315:7 Stctrl_1__awaitfor.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:319:11 Stctrl_1__awaitfor.s');
    return _s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:325:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__awaitfor();
    o.s = a;
    final r = o.s;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__await': flow_setter_arg_field__await, 'flow_setter_arg_field__then': flow_setter_arg_field__then, 'flow_setter_arg_field__listen': flow_setter_arg_field__listen, 'flow_setter_arg_field__listen_async': flow_setter_arg_field__listen_async, 'flow_setter_arg_field__awaitfor': flow_setter_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
