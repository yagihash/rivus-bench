import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__await {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:13:16 Ixflow_store_load__await.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:17:17 Ixflow_store_load__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__await();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__await() async {
  p('fixture.dart:33:14 flow_store_load__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Ixflow_store_load__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:41:16 Ixflow_store_load__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:45:17 Ixflow_store_load__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__then();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__then() async {
  p('fixture.dart:61:14 flow_store_load__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Ixflow_store_load__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:70:16 Ixflow_store_load__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:74:17 Ixflow_store_load__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__listen();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__listen() async {
  p('fixture.dart:90:14 flow_store_load__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Ixflow_store_load__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:103:16 Ixflow_store_load__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:107:17 Ixflow_store_load__awaitfor.[]=');
    _v = x;
  }
}

Future<void> flow_store_load__awaitfor() async {
  p('fixture.dart:113:14 flow_store_load__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__awaitfor();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class Ixctrl_1__await {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:129:16 Ixctrl_1__await.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:133:17 Ixctrl_1__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:139:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__await();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:149:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Ixctrl_1__then {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:157:16 Ixctrl_1__then.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:161:17 Ixctrl_1__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__then();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:177:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Ixctrl_1__listen {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:186:16 Ixctrl_1__listen.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:190:17 Ixctrl_1__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:196:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__listen();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:206:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Ixctrl_1__awaitfor {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:219:16 Ixctrl_1__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:223:17 Ixctrl_1__awaitfor.[]=');
    _v = x;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:229:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__awaitfor();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class Ixflow_store_load_string__await {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:245:19 Ixflow_store_load_string__await.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:249:17 Ixflow_store_load_string__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__await();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__await() async {
  p('fixture.dart:265:14 flow_store_load_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Ixflow_store_load_string__then {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:273:19 Ixflow_store_load_string__then.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:277:17 Ixflow_store_load_string__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__then();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__then() async {
  p('fixture.dart:293:14 flow_store_load_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Ixflow_store_load_string__listen {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:302:19 Ixflow_store_load_string__listen.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:306:17 Ixflow_store_load_string__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__listen();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__listen() async {
  p('fixture.dart:322:14 flow_store_load_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Ixflow_store_load_string__awaitfor {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:335:19 Ixflow_store_load_string__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:339:17 Ixflow_store_load_string__awaitfor.[]=');
    _v = x;
  }
}

Future<void> flow_store_load_string__awaitfor() async {
  p('fixture.dart:345:14 flow_store_load_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__awaitfor();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

class Ixctrl_2__await {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:361:19 Ixctrl_2__await.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:365:17 Ixctrl_2__await.[]=');
    _v = x;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:371:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__await();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:381:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Ixctrl_2__then {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:389:19 Ixctrl_2__then.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:393:17 Ixctrl_2__then.[]=');
    _v = x;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:399:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__then();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:409:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Ixctrl_2__listen {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:418:19 Ixctrl_2__listen.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:422:17 Ixctrl_2__listen.[]=');
    _v = x;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:428:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__listen();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:438:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Ixctrl_2__awaitfor {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:451:19 Ixctrl_2__awaitfor.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:455:17 Ixctrl_2__awaitfor.[]=');
    _v = x;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:461:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__awaitfor();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__await': flow_store_load__await, 'flow_store_load__then': flow_store_load__then, 'flow_store_load__listen': flow_store_load__listen, 'flow_store_load__awaitfor': flow_store_load__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_store_load_string__await': flow_store_load_string__await, 'flow_store_load_string__then': flow_store_load_string__then, 'flow_store_load_string__listen': flow_store_load_string__listen, 'flow_store_load_string__awaitfor': flow_store_load_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
