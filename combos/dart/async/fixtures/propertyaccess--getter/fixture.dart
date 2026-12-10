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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxAwaitE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__await(a).v;
  final y = Gxflow_getter_field__await(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__await() async {
  p('fixture.dart:34:14 flow_getter_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Gxflow_getter_field__then {
  final int _v;
  Gxflow_getter_field__then(this._v);
  int get v {
    p('fixture.dart:43:11 Gxflow_getter_field__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:47:11 Gxflow_getter_field__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:53:14 ctxThenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__then(a).v;
  final y = Gxflow_getter_field__then(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__then() async {
  p('fixture.dart:63:14 flow_getter_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Gxflow_getter_field__listen {
  final int _v;
  Gxflow_getter_field__listen(this._v);
  int get v {
    p('fixture.dart:73:11 Gxflow_getter_field__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:77:11 Gxflow_getter_field__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:83:14 ctxListenE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__listen(a).v;
  final y = Gxflow_getter_field__listen(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__listen() async {
  p('fixture.dart:93:14 flow_getter_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:98:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_getter_field__listen_async {
  final int _v;
  Gxflow_getter_field__listen_async(this._v);
  int get v {
    p('fixture.dart:112:11 Gxflow_getter_field__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:116:11 Gxflow_getter_field__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:122:14 ctxListenAE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__listen_async(a).v;
  final y = Gxflow_getter_field__listen_async(b).w;
  sink(x + y);
}

Future<void> flow_getter_field__listen_async() async {
  p('fixture.dart:132:14 flow_getter_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:137:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_getter_field__awaitfor {
  final int _v;
  Gxflow_getter_field__awaitfor(this._v);
  int get v {
    p('fixture.dart:151:11 Gxflow_getter_field__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:155:11 Gxflow_getter_field__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_getter_field__awaitfor() async {
  p('fixture.dart:161:14 flow_getter_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__awaitfor(a).v;
    final y = Gxflow_getter_field__awaitfor(b).w;
    sink(x + y);
  }
}

class Gxctrl_1__await {
  final int _v;
  Gxctrl_1__await(this._v);
  int get v {
    p('fixture.dart:178:11 Gxctrl_1__await.v');
    return _v;
  }
  int get w {
    p('fixture.dart:182:11 Gxctrl_1__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:188:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__await(a).v;
  final y = Gxctrl_1__await(b).w;
  sink(x + y);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Gxctrl_1__then {
  final int _v;
  Gxctrl_1__then(this._v);
  int get v {
    p('fixture.dart:207:11 Gxctrl_1__then.v');
    return _v;
  }
  int get w {
    p('fixture.dart:211:11 Gxctrl_1__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:217:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__then(a).v;
  final y = Gxctrl_1__then(b).w;
  sink(x + y);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Gxctrl_1__listen {
  final int _v;
  Gxctrl_1__listen(this._v);
  int get v {
    p('fixture.dart:237:11 Gxctrl_1__listen.v');
    return _v;
  }
  int get w {
    p('fixture.dart:241:11 Gxctrl_1__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:247:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__listen(a).v;
  final y = Gxctrl_1__listen(b).w;
  sink(x + y);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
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
    p('fixture.dart:276:11 Gxctrl_1__listen_async.v');
    return _v;
  }
  int get w {
    p('fixture.dart:280:11 Gxctrl_1__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:286:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__listen_async(a).v;
  final y = Gxctrl_1__listen_async(b).w;
  sink(x + y);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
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
    p('fixture.dart:315:11 Gxctrl_1__awaitfor.v');
    return _v;
  }
  int get w {
    p('fixture.dart:319:11 Gxctrl_1__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:325:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__awaitfor(a).v;
    final y = Gxctrl_1__awaitfor(b).w;
    sink(x + y);
  }
}

class Gxflow_getter_field_string__await {
  final String _v;
  Gxflow_getter_field_string__await(this._v);
  String get v {
    p('fixture.dart:342:14 Gxflow_getter_field_string__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:346:14 Gxflow_getter_field_string__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:352:14 ctxAwaitSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__await(a).v;
  final y = Gxflow_getter_field_string__await(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__await() async {
  p('fixture.dart:362:14 flow_getter_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Gxflow_getter_field_string__then {
  final String _v;
  Gxflow_getter_field_string__then(this._v);
  String get v {
    p('fixture.dart:371:14 Gxflow_getter_field_string__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:375:14 Gxflow_getter_field_string__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:381:14 ctxThenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__then(a).v;
  final y = Gxflow_getter_field_string__then(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__then() async {
  p('fixture.dart:391:14 flow_getter_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Gxflow_getter_field_string__listen {
  final String _v;
  Gxflow_getter_field_string__listen(this._v);
  String get v {
    p('fixture.dart:401:14 Gxflow_getter_field_string__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:405:14 Gxflow_getter_field_string__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:411:14 ctxListenSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__listen(a).v;
  final y = Gxflow_getter_field_string__listen(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__listen() async {
  p('fixture.dart:421:14 flow_getter_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:426:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_getter_field_string__listen_async {
  final String _v;
  Gxflow_getter_field_string__listen_async(this._v);
  String get v {
    p('fixture.dart:440:14 Gxflow_getter_field_string__listen_async.v');
    return _v;
  }
  String get w {
    p('fixture.dart:444:14 Gxflow_getter_field_string__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:450:14 ctxListenASE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__listen_async(a).v;
  final y = Gxflow_getter_field_string__listen_async(b).w;
  sinkString(x + y);
}

Future<void> flow_getter_field_string__listen_async() async {
  p('fixture.dart:460:14 flow_getter_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:465:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Gxflow_getter_field_string__awaitfor {
  final String _v;
  Gxflow_getter_field_string__awaitfor(this._v);
  String get v {
    p('fixture.dart:479:14 Gxflow_getter_field_string__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:483:14 Gxflow_getter_field_string__awaitfor.w');
    return _v + _v;
  }
}

Future<void> flow_getter_field_string__awaitfor() async {
  p('fixture.dart:489:14 flow_getter_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__awaitfor(a).v;
    final y = Gxflow_getter_field_string__awaitfor(b).w;
    sinkString(x + y);
  }
}

class Gxctrl_2__await {
  final String _v;
  Gxctrl_2__await(this._v);
  String get v {
    p('fixture.dart:506:14 Gxctrl_2__await.v');
    return _v;
  }
  String get w {
    p('fixture.dart:510:14 Gxctrl_2__await.w');
    return _v + _v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:516:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__await(a).v;
  final y = Gxctrl_2__await(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:526:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Gxctrl_2__then {
  final String _v;
  Gxctrl_2__then(this._v);
  String get v {
    p('fixture.dart:535:14 Gxctrl_2__then.v');
    return _v;
  }
  String get w {
    p('fixture.dart:539:14 Gxctrl_2__then.w');
    return _v + _v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:545:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__then(a).v;
  final y = Gxctrl_2__then(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:555:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Gxctrl_2__listen {
  final String _v;
  Gxctrl_2__listen(this._v);
  String get v {
    p('fixture.dart:565:14 Gxctrl_2__listen.v');
    return _v;
  }
  String get w {
    p('fixture.dart:569:14 Gxctrl_2__listen.w');
    return _v + _v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:575:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__listen(a).v;
  final y = Gxctrl_2__listen(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:585:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:590:74 func-lit');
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
    p('fixture.dart:604:14 Gxctrl_2__listen_async.v');
    return _v;
  }
  String get w {
    p('fixture.dart:608:14 Gxctrl_2__listen_async.w');
    return _v + _v;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:614:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__listen_async(a).v;
  final y = Gxctrl_2__listen_async(b).w;
  sinkString(x + y);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:624:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:629:74 func-lit');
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
    p('fixture.dart:643:14 Gxctrl_2__awaitfor.v');
    return _v;
  }
  String get w {
    p('fixture.dart:647:14 Gxctrl_2__awaitfor.w');
    return _v + _v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:653:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__awaitfor(a).v;
    final y = Gxctrl_2__awaitfor(b).w;
    sinkString(x + y);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__await': flow_getter_field__await, 'flow_getter_field__then': flow_getter_field__then, 'flow_getter_field__listen': flow_getter_field__listen, 'flow_getter_field__listen_async': flow_getter_field__listen_async, 'flow_getter_field__awaitfor': flow_getter_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_getter_field_string__await': flow_getter_field_string__await, 'flow_getter_field_string__then': flow_getter_field_string__then, 'flow_getter_field_string__listen': flow_getter_field_string__listen, 'flow_getter_field_string__listen_async': flow_getter_field_string__listen_async, 'flow_getter_field_string__awaitfor': flow_getter_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
