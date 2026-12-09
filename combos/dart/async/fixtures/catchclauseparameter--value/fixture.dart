import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> flow_catch_param_value__await() async {
  p('fixture.dart:23:14 flow_catch_param_value__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> flow_catch_param_value__then() async {
  p('fixture.dart:41:14 flow_catch_param_value__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> flow_catch_param_value__listen() async {
  p('fixture.dart:60:14 flow_catch_param_value__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:65:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_param_value__awaitfor() async {
  p('fixture.dart:76:14 flow_catch_param_value__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:92:14 ctxAwaitC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:104:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:110:14 ctxThenC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:122:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxListenC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:141:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:146:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:157:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:173:14 ctxAwaitSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> flow_catch_param_value_string__await() async {
  p('fixture.dart:185:14 flow_catch_param_value_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:191:14 ctxThenSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> flow_catch_param_value_string__then() async {
  p('fixture.dart:203:14 flow_catch_param_value_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:210:14 ctxListenSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> flow_catch_param_value_string__listen() async {
  p('fixture.dart:222:14 flow_catch_param_value_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:227:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_param_value_string__awaitfor() async {
  p('fixture.dart:238:14 flow_catch_param_value_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    var x = "c20";
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:254:14 ctxAwaitSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:266:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:272:14 ctxThenSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:284:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:291:14 ctxListenSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:303:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:308:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:319:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    var x = ctxSrc;
    try {
      throw "c10";
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value__await': flow_catch_param_value__await, 'flow_catch_param_value__then': flow_catch_param_value__then, 'flow_catch_param_value__listen': flow_catch_param_value__listen, 'flow_catch_param_value__awaitfor': flow_catch_param_value__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_catch_param_value_string__await': flow_catch_param_value_string__await, 'flow_catch_param_value_string__then': flow_catch_param_value_string__then, 'flow_catch_param_value_string__listen': flow_catch_param_value_string__listen, 'flow_catch_param_value_string__awaitfor': flow_catch_param_value_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
