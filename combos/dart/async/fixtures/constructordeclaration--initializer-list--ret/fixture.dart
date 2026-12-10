import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field__await {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__await(int v) : a = v, b = 0;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__await(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__await() async {
  p('fixture.dart:25:14 flow_init_list_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Ilflow_init_list_arg_field__then {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__then(int v) : a = v, b = 0;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__then(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__then() async {
  p('fixture.dart:46:14 flow_init_list_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Ilflow_init_list_arg_field__listen {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__listen(int v) : a = v, b = 0;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__listen(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__listen() async {
  p('fixture.dart:68:14 flow_init_list_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ilflow_init_list_arg_field__listen_async {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__listen_async(int v) : a = v, b = 0;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:91:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__listen_async(a).a;
  return r;
}

Future<void> flow_init_list_arg_field__listen_async() async {
  p('fixture.dart:99:14 flow_init_list_arg_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:104:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ilflow_init_list_arg_field__awaitfor {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__awaitfor(int v) : a = v, b = 0;
}

Future<void> flow_init_list_arg_field__awaitfor() async {
  p('fixture.dart:122:14 flow_init_list_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Ilflow_init_list_arg_field__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Ilctrl_1__await {
  final int a;
  final int b;
  Ilctrl_1__await(int v) : a = v, b = 0;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:142:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__await(a).a;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Ilctrl_1__then {
  final int a;
  final int b;
  Ilctrl_1__then(int v) : a = v, b = 0;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:163:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__then(a).a;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Ilctrl_1__listen {
  final int a;
  final int b;
  Ilctrl_1__listen(int v) : a = v, b = 0;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:185:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__listen(a).a;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:193:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:198:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ilctrl_1__listen_async {
  final int a;
  final int b;
  Ilctrl_1__listen_async(int v) : a = v, b = 0;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:216:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__listen_async(a).a;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:224:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:229:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Ilctrl_1__awaitfor {
  final int a;
  final int b;
  Ilctrl_1__awaitfor(int v) : a = v, b = 0;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:247:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Ilctrl_1__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field__await': flow_init_list_arg_field__await, 'flow_init_list_arg_field__then': flow_init_list_arg_field__then, 'flow_init_list_arg_field__listen': flow_init_list_arg_field__listen, 'flow_init_list_arg_field__listen_async': flow_init_list_arg_field__listen_async, 'flow_init_list_arg_field__awaitfor': flow_init_list_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
