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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__await();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> flow_setter_arg_field__await() async {
  p('fixture.dart:33:14 flow_setter_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Stflow_setter_arg_field__then {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:41:7 Stflow_setter_arg_field__then.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:45:11 Stflow_setter_arg_field__then.s');
    return _s;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__then();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> flow_setter_arg_field__then() async {
  p('fixture.dart:61:14 flow_setter_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Stflow_setter_arg_field__listen {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:70:7 Stflow_setter_arg_field__listen.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:74:11 Stflow_setter_arg_field__listen.s');
    return _s;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__listen();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> flow_setter_arg_field__listen() async {
  p('fixture.dart:90:14 flow_setter_arg_field__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Stflow_setter_arg_field__awaitfor {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:103:7 Stflow_setter_arg_field__awaitfor.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:107:11 Stflow_setter_arg_field__awaitfor.s');
    return _s;
  }
}

Future<void> flow_setter_arg_field__awaitfor() async {
  p('fixture.dart:113:14 flow_setter_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__awaitfor();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

class Stctrl_1__await {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:129:7 Stctrl_1__await.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:133:11 Stctrl_1__await.s');
    return _s;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:139:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__await();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:149:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Stctrl_1__then {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:157:7 Stctrl_1__then.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:161:11 Stctrl_1__then.s');
    return _s;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__then();
  o.s = a;
  final r = o.s;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:177:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Stctrl_1__listen {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:186:7 Stctrl_1__listen.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:190:11 Stctrl_1__listen.s');
    return _s;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:196:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__listen();
  o.s = a;
  final r = o.s;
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

class Stctrl_1__awaitfor {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:219:7 Stctrl_1__awaitfor.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:223:11 Stctrl_1__awaitfor.s');
    return _s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:229:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__awaitfor();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

class Stflow_setter_arg_field_string__await {
  String _s = "";
  set s(String v) {
    p('fixture.dart:245:7 Stflow_setter_arg_field_string__await.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:249:14 Stflow_setter_arg_field_string__await.s');
    return _s;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__await();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> flow_setter_arg_field_string__await() async {
  p('fixture.dart:265:14 flow_setter_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Stflow_setter_arg_field_string__then {
  String _s = "";
  set s(String v) {
    p('fixture.dart:273:7 Stflow_setter_arg_field_string__then.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:277:14 Stflow_setter_arg_field_string__then.s');
    return _s;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__then();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> flow_setter_arg_field_string__then() async {
  p('fixture.dart:293:14 flow_setter_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Stflow_setter_arg_field_string__listen {
  String _s = "";
  set s(String v) {
    p('fixture.dart:302:7 Stflow_setter_arg_field_string__listen.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:306:14 Stflow_setter_arg_field_string__listen.s');
    return _s;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__listen();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> flow_setter_arg_field_string__listen() async {
  p('fixture.dart:322:14 flow_setter_arg_field_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Stflow_setter_arg_field_string__awaitfor {
  String _s = "";
  set s(String v) {
    p('fixture.dart:335:7 Stflow_setter_arg_field_string__awaitfor.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:339:14 Stflow_setter_arg_field_string__awaitfor.s');
    return _s;
  }
}

Future<void> flow_setter_arg_field_string__awaitfor() async {
  p('fixture.dart:345:14 flow_setter_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Stflow_setter_arg_field_string__awaitfor();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

class Stctrl_2__await {
  String _s = "";
  set s(String v) {
    p('fixture.dart:361:7 Stctrl_2__await.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:365:14 Stctrl_2__await.s');
    return _s;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:371:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__await();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:381:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Stctrl_2__then {
  String _s = "";
  set s(String v) {
    p('fixture.dart:389:7 Stctrl_2__then.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:393:14 Stctrl_2__then.s');
    return _s;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:399:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__then();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:409:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Stctrl_2__listen {
  String _s = "";
  set s(String v) {
    p('fixture.dart:418:7 Stctrl_2__listen.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:422:14 Stctrl_2__listen.s');
    return _s;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:428:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__listen();
  o.s = a;
  final r = o.s;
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

class Stctrl_2__awaitfor {
  String _s = "";
  set s(String v) {
    p('fixture.dart:451:7 Stctrl_2__awaitfor.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:455:14 Stctrl_2__awaitfor.s');
    return _s;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:461:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Stctrl_2__awaitfor();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__await': flow_setter_arg_field__await, 'flow_setter_arg_field__then': flow_setter_arg_field__then, 'flow_setter_arg_field__listen': flow_setter_arg_field__listen, 'flow_setter_arg_field__awaitfor': flow_setter_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_setter_arg_field_string__await': flow_setter_arg_field_string__await, 'flow_setter_arg_field_string__then': flow_setter_arg_field_string__then, 'flow_setter_arg_field_string__listen': flow_setter_arg_field_string__listen, 'flow_setter_arg_field_string__awaitfor': flow_setter_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
