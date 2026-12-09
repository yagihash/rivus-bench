import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__await {
  int v = 0;
}

extension BxExtflow_extension_method_arg__await on Bxflow_extension_method_arg__await {
  int add(int by) {
    p('fixture.dart:16:7 BxExtflow_extension_method_arg__await.add');
    return v + by;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__await();
  final r = b.add(a);
  sink(r);
}

Future<void> flow_extension_method_arg__await() async {
  p('fixture.dart:31:14 flow_extension_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bxflow_extension_method_arg__then {
  int v = 0;
}

extension BxExtflow_extension_method_arg__then on Bxflow_extension_method_arg__then {
  int add(int by) {
    p('fixture.dart:42:7 BxExtflow_extension_method_arg__then.add');
    return v + by;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__then();
  final r = b.add(a);
  sink(r);
}

Future<void> flow_extension_method_arg__then() async {
  p('fixture.dart:57:14 flow_extension_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bxflow_extension_method_arg__listen {
  int v = 0;
}

extension BxExtflow_extension_method_arg__listen on Bxflow_extension_method_arg__listen {
  int add(int by) {
    p('fixture.dart:69:7 BxExtflow_extension_method_arg__listen.add');
    return v + by;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:75:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__listen();
  final r = b.add(a);
  sink(r);
}

Future<void> flow_extension_method_arg__listen() async {
  p('fixture.dart:84:14 flow_extension_method_arg__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bxflow_extension_method_arg__awaitfor {
  int v = 0;
}

extension BxExtflow_extension_method_arg__awaitfor on Bxflow_extension_method_arg__awaitfor {
  int add(int by) {
    p('fixture.dart:100:7 BxExtflow_extension_method_arg__awaitfor.add');
    return v + by;
  }
}

Future<void> flow_extension_method_arg__awaitfor() async {
  p('fixture.dart:106:14 flow_extension_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__awaitfor();
    final r = b.add(a);
    sink(r);
  }
}

class Bxctrl_1__await {
  int v = 0;
}

extension BxExtctrl_1__await on Bxctrl_1__await {
  int add(int by) {
    p('fixture.dart:124:7 BxExtctrl_1__await.add');
    return v + by;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__await();
  final r = b.add(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:139:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bxctrl_1__then {
  int v = 0;
}

extension BxExtctrl_1__then on Bxctrl_1__then {
  int add(int by) {
    p('fixture.dart:150:7 BxExtctrl_1__then.add');
    return v + by;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__then();
  final r = b.add(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:165:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bxctrl_1__listen {
  int v = 0;
}

extension BxExtctrl_1__listen on Bxctrl_1__listen {
  int add(int by) {
    p('fixture.dart:177:7 BxExtctrl_1__listen.add');
    return v + by;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:183:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__listen();
  final r = b.add(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:192:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bxctrl_1__awaitfor {
  int v = 0;
}

extension BxExtctrl_1__awaitfor on Bxctrl_1__awaitfor {
  int add(int by) {
    p('fixture.dart:208:7 BxExtctrl_1__awaitfor.add');
    return v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:214:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__awaitfor();
    final r = b.add(a);
    sink(r);
  }
}

class Bxflow_extension_method_arg_string__await {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__await on Bxflow_extension_method_arg_string__await {
  String add(String by) {
    p('fixture.dart:232:10 BxExtflow_extension_method_arg_string__await.add');
    return v + by;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:238:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__await();
  final r = b.add(a);
  sinkString(r);
}

Future<void> flow_extension_method_arg_string__await() async {
  p('fixture.dart:247:14 flow_extension_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bxflow_extension_method_arg_string__then {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__then on Bxflow_extension_method_arg_string__then {
  String add(String by) {
    p('fixture.dart:258:10 BxExtflow_extension_method_arg_string__then.add');
    return v + by;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:264:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__then();
  final r = b.add(a);
  sinkString(r);
}

Future<void> flow_extension_method_arg_string__then() async {
  p('fixture.dart:273:14 flow_extension_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bxflow_extension_method_arg_string__listen {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__listen on Bxflow_extension_method_arg_string__listen {
  String add(String by) {
    p('fixture.dart:285:10 BxExtflow_extension_method_arg_string__listen.add');
    return v + by;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:291:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__listen();
  final r = b.add(a);
  sinkString(r);
}

Future<void> flow_extension_method_arg_string__listen() async {
  p('fixture.dart:300:14 flow_extension_method_arg_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bxflow_extension_method_arg_string__awaitfor {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__awaitfor on Bxflow_extension_method_arg_string__awaitfor {
  String add(String by) {
    p('fixture.dart:316:10 BxExtflow_extension_method_arg_string__awaitfor.add');
    return v + by;
  }
}

Future<void> flow_extension_method_arg_string__awaitfor() async {
  p('fixture.dart:322:14 flow_extension_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_extension_method_arg_string__awaitfor();
    final r = b.add(a);
    sinkString(r);
  }
}

class Bxctrl_2__await {
  String v = "";
}

extension BxExtctrl_2__await on Bxctrl_2__await {
  String add(String by) {
    p('fixture.dart:340:10 BxExtctrl_2__await.add');
    return v + by;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:346:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__await();
  final r = b.add(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:355:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bxctrl_2__then {
  String v = "";
}

extension BxExtctrl_2__then on Bxctrl_2__then {
  String add(String by) {
    p('fixture.dart:366:10 BxExtctrl_2__then.add');
    return v + by;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:372:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__then();
  final r = b.add(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:381:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bxctrl_2__listen {
  String v = "";
}

extension BxExtctrl_2__listen on Bxctrl_2__listen {
  String add(String by) {
    p('fixture.dart:393:10 BxExtctrl_2__listen.add');
    return v + by;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:399:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__listen();
  final r = b.add(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:408:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bxctrl_2__awaitfor {
  String v = "";
}

extension BxExtctrl_2__awaitfor on Bxctrl_2__awaitfor {
  String add(String by) {
    p('fixture.dart:424:10 BxExtctrl_2__awaitfor.add');
    return v + by;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:430:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__awaitfor();
    final r = b.add(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__await': flow_extension_method_arg__await, 'flow_extension_method_arg__then': flow_extension_method_arg__then, 'flow_extension_method_arg__listen': flow_extension_method_arg__listen, 'flow_extension_method_arg__awaitfor': flow_extension_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extension_method_arg_string__await': flow_extension_method_arg_string__await, 'flow_extension_method_arg_string__then': flow_extension_method_arg_string__then, 'flow_extension_method_arg_string__listen': flow_extension_method_arg_string__listen, 'flow_extension_method_arg_string__awaitfor': flow_extension_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
