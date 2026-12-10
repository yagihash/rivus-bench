import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_patfield_second__await {
  final int first;
  final int second;
  const Pairflow_patfield_second__await(this.first, this.second);
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__await(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__await(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__await() async {
  p('fixture.dart:28:14 flow_patfield_second__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Pairflow_patfield_second__then {
  final int first;
  final int second;
  const Pairflow_patfield_second__then(this.first, this.second);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:40:14 ctxThenI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__then(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__then(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__then() async {
  p('fixture.dart:51:14 flow_patfield_second__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Pairflow_patfield_second__listen {
  final int first;
  final int second;
  const Pairflow_patfield_second__listen(this.first, this.second);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__listen(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__listen(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__listen() async {
  p('fixture.dart:75:14 flow_patfield_second__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:80:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairflow_patfield_second__listen_async {
  final int first;
  final int second;
  const Pairflow_patfield_second__listen_async(this.first, this.second);
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:97:14 ctxListenAI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__listen_async(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__listen_async(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__listen_async() async {
  p('fixture.dart:108:14 flow_patfield_second__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:113:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairflow_patfield_second__awaitfor {
  final int first;
  final int second;
  const Pairflow_patfield_second__awaitfor(this.first, this.second);
}

Future<void> flow_patfield_second__awaitfor() async {
  p('fixture.dart:130:14 flow_patfield_second__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__awaitfor(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__awaitfor(second: var v)) {
      sink(v);
    }
  }
}

class Pairctrl_1__await {
  final int first;
  final int second;
  const Pairctrl_1__await(this.first, this.second);
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:151:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__await(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__await(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Pairctrl_1__then {
  final int first;
  final int second;
  const Pairctrl_1__then(this.first, this.second);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:174:14 ctxThenC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__then(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__then(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Pairctrl_1__listen {
  final int first;
  final int second;
  const Pairctrl_1__listen(this.first, this.second);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__listen(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__listen(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_1__listen_async {
  final int first;
  final int second;
  const Pairctrl_1__listen_async(this.first, this.second);
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:231:14 ctxListenAC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__listen_async(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__listen_async(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_1__awaitfor {
  final int first;
  final int second;
  const Pairctrl_1__awaitfor(this.first, this.second);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:264:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__awaitfor(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__awaitfor(second: var v)) {
      sink(v);
    }
  }
}

class Pairflow_patfield_second_string__await {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__await(this.first, this.second);
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:285:14 ctxAwaitSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__await(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__await(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__await() async {
  p('fixture.dart:296:14 flow_patfield_second_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

class Pairflow_patfield_second_string__then {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__then(this.first, this.second);
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:308:14 ctxThenSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__then(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__then(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__then() async {
  p('fixture.dart:319:14 flow_patfield_second_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

class Pairflow_patfield_second_string__listen {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__listen(this.first, this.second);
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:332:14 ctxListenSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__listen(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__listen(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__listen() async {
  p('fixture.dart:343:14 flow_patfield_second_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:348:74 func-lit');
    ctxPending = ctxListenSI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairflow_patfield_second_string__listen_async {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__listen_async(this.first, this.second);
}

Future<void> ctxListenASI(String ctxSrc) async {
  p('fixture.dart:365:14 ctxListenASI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__listen_async(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__listen_async(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__listen_async() async {
  p('fixture.dart:376:14 flow_patfield_second_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:381:74 func-lit');
    ctxPending = ctxListenASI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairflow_patfield_second_string__awaitfor {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__awaitfor(this.first, this.second);
}

Future<void> flow_patfield_second_string__awaitfor() async {
  p('fixture.dart:398:14 flow_patfield_second_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = ctxSrc;
    final pr = Pairflow_patfield_second_string__awaitfor(a, b);
    final u = "c30";
    if (pr case Pairflow_patfield_second_string__awaitfor(second: var v)) {
      sinkString(v);
    }
  }
}

class Pairctrl_2__await {
  final String first;
  final String second;
  const Pairctrl_2__await(this.first, this.second);
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:419:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__await(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__await(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:430:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Pairctrl_2__then {
  final String first;
  final String second;
  const Pairctrl_2__then(this.first, this.second);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:442:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__then(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__then(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:453:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Pairctrl_2__listen {
  final String first;
  final String second;
  const Pairctrl_2__listen(this.first, this.second);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:466:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__listen(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__listen(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:477:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:482:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_2__listen_async {
  final String first;
  final String second;
  const Pairctrl_2__listen_async(this.first, this.second);
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:499:14 ctxListenASC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__listen_async(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__listen_async(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:510:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:515:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Pairctrl_2__awaitfor {
  final String first;
  final String second;
  const Pairctrl_2__awaitfor(this.first, this.second);
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:532:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final pr = Pairctrl_2__awaitfor(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_2__awaitfor(second: var v)) {
      sinkString(v);
    }
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__await': flow_patfield_second__await, 'flow_patfield_second__then': flow_patfield_second__then, 'flow_patfield_second__listen': flow_patfield_second__listen, 'flow_patfield_second__listen_async': flow_patfield_second__listen_async, 'flow_patfield_second__awaitfor': flow_patfield_second__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_patfield_second_string__await': flow_patfield_second_string__await, 'flow_patfield_second_string__then': flow_patfield_second_string__then, 'flow_patfield_second_string__listen': flow_patfield_second_string__listen, 'flow_patfield_second_string__listen_async': flow_patfield_second_string__listen_async, 'flow_patfield_second_string__awaitfor': flow_patfield_second_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
