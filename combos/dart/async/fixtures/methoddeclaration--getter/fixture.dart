import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__await {
  int s = 0;
  int get g {
    p('fixture.dart:13:11 Gtflow_getter_field_result__await.g');
    return s;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__await();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__await() async {
  p('fixture.dart:29:14 flow_getter_field_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Gtflow_getter_field_result__then {
  int s = 0;
  int get g {
    p('fixture.dart:37:11 Gtflow_getter_field_result__then.g');
    return s;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__then();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__then() async {
  p('fixture.dart:53:14 flow_getter_field_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Gtflow_getter_field_result__listen {
  int s = 0;
  int get g {
    p('fixture.dart:62:11 Gtflow_getter_field_result__listen.g');
    return s;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__listen();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> flow_getter_field_result__listen() async {
  p('fixture.dart:78:14 flow_getter_field_result__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gtflow_getter_field_result__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:91:11 Gtflow_getter_field_result__awaitfor.g');
    return s;
  }
}

Future<void> flow_getter_field_result__awaitfor() async {
  p('fixture.dart:97:14 flow_getter_field_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__awaitfor();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

class Gtctrl_1__await {
  int s = 0;
  int get g {
    p('fixture.dart:113:11 Gtctrl_1__await.g');
    return s;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__await();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Gtctrl_1__then {
  int s = 0;
  int get g {
    p('fixture.dart:137:11 Gtctrl_1__then.g');
    return s;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:143:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__then();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:153:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Gtctrl_1__listen {
  int s = 0;
  int get g {
    p('fixture.dart:162:11 Gtctrl_1__listen.g');
    return s;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:168:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__listen();
  o.s = a;
  final r = o.g;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:178:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gtctrl_1__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:191:11 Gtctrl_1__awaitfor.g');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:197:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__awaitfor();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

class Gtflow_getter_field_result_string__await {
  String s = "";
  String get g {
    p('fixture.dart:213:14 Gtflow_getter_field_result_string__await.g');
    return s;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:219:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__await();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__await() async {
  p('fixture.dart:229:14 flow_getter_field_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Gtflow_getter_field_result_string__then {
  String s = "";
  String get g {
    p('fixture.dart:237:14 Gtflow_getter_field_result_string__then.g');
    return s;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:243:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__then();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__then() async {
  p('fixture.dart:253:14 flow_getter_field_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Gtflow_getter_field_result_string__listen {
  String s = "";
  String get g {
    p('fixture.dart:262:14 Gtflow_getter_field_result_string__listen.g');
    return s;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:268:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__listen();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> flow_getter_field_result_string__listen() async {
  p('fixture.dart:278:14 flow_getter_field_result_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gtflow_getter_field_result_string__awaitfor {
  String s = "";
  String get g {
    p('fixture.dart:291:14 Gtflow_getter_field_result_string__awaitfor.g');
    return s;
  }
}

Future<void> flow_getter_field_result_string__awaitfor() async {
  p('fixture.dart:297:14 flow_getter_field_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Gtflow_getter_field_result_string__awaitfor();
    o.s = a;
    final r = o.g;
    sinkString(r);
  }
}

class Gtctrl_2__await {
  String s = "";
  String get g {
    p('fixture.dart:313:14 Gtctrl_2__await.g');
    return s;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:319:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__await();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:329:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Gtctrl_2__then {
  String s = "";
  String get g {
    p('fixture.dart:337:14 Gtctrl_2__then.g');
    return s;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:343:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__then();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:353:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Gtctrl_2__listen {
  String s = "";
  String get g {
    p('fixture.dart:362:14 Gtctrl_2__listen.g');
    return s;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:368:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__listen();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:378:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Gtctrl_2__awaitfor {
  String s = "";
  String get g {
    p('fixture.dart:391:14 Gtctrl_2__awaitfor.g');
    return s;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:397:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Gtctrl_2__awaitfor();
    o.s = a;
    final r = o.g;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__await': flow_getter_field_result__await, 'flow_getter_field_result__then': flow_getter_field_result__then, 'flow_getter_field_result__listen': flow_getter_field_result__listen, 'flow_getter_field_result__awaitfor': flow_getter_field_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_getter_field_result_string__await': flow_getter_field_result_string__await, 'flow_getter_field_result_string__then': flow_getter_field_result_string__then, 'flow_getter_field_result_string__listen': flow_getter_field_result_string__listen, 'flow_getter_field_result_string__awaitfor': flow_getter_field_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
