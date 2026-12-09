import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  int pass(int v) {
    p('fixture.dart:13:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

Future<void> flow_fn_arg_return__await() async {
  p('fixture.dart:23:14 flow_fn_arg_return__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  int pass(int v) {
    p('fixture.dart:31:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

Future<void> flow_fn_arg_return__then() async {
  p('fixture.dart:41:14 flow_fn_arg_return__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  int pass(int v) {
    p('fixture.dart:50:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

Future<void> flow_fn_arg_return__listen() async {
  p('fixture.dart:60:14 flow_fn_arg_return__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_fn_arg_return__awaitfor() async {
  p('fixture.dart:71:14 flow_fn_arg_return__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    int pass(int v) {
      p('fixture.dart:76:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:87:14 ctxAwaitC');
  int pass(int v) {
    p('fixture.dart:89:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:99:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:105:14 ctxThenC');
  int pass(int v) {
    p('fixture.dart:107:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:117:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxListenC');
  int pass(int v) {
    p('fixture.dart:126:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:136:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:147:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    int pass(int v) {
      p('fixture.dart:152:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitSE');
  String pass(String v) {
    p('fixture.dart:165:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

Future<void> flow_fn_arg_return_string__await() async {
  p('fixture.dart:175:14 flow_fn_arg_return_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:181:14 ctxThenSE');
  String pass(String v) {
    p('fixture.dart:183:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

Future<void> flow_fn_arg_return_string__then() async {
  p('fixture.dart:193:14 flow_fn_arg_return_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxListenSE');
  String pass(String v) {
    p('fixture.dart:202:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

Future<void> flow_fn_arg_return_string__listen() async {
  p('fixture.dart:212:14 flow_fn_arg_return_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_fn_arg_return_string__awaitfor() async {
  p('fixture.dart:223:14 flow_fn_arg_return_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    String pass(String v) {
      p('fixture.dart:228:12 pass');
      return v;
    }
    final a = ctxSrc;
    final u = "c20";
    final r = pass(a);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitSC');
  String pass(String v) {
    p('fixture.dart:241:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:251:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:257:14 ctxThenSC');
  String pass(String v) {
    p('fixture.dart:259:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:269:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxListenSC');
  String pass(String v) {
    p('fixture.dart:278:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:288:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:299:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    String pass(String v) {
      p('fixture.dart:304:12 pass');
      return v;
    }
    final a = "c10";
    final u = ctxSrc;
    final r = pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__await': flow_fn_arg_return__await, 'flow_fn_arg_return__then': flow_fn_arg_return__then, 'flow_fn_arg_return__listen': flow_fn_arg_return__listen, 'flow_fn_arg_return__awaitfor': flow_fn_arg_return__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_fn_arg_return_string__await': flow_fn_arg_return_string__await, 'flow_fn_arg_return_string__then': flow_fn_arg_return_string__then, 'flow_fn_arg_return_string__listen': flow_fn_arg_return_string__listen, 'flow_fn_arg_return_string__awaitfor': flow_fn_arg_return_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
