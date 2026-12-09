import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

Future<void> flow_block_outer__await() async {
  p('fixture.dart:21:14 flow_block_outer__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:27:14 ctxThenE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

Future<void> flow_block_outer__then() async {
  p('fixture.dart:37:14 flow_block_outer__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:44:14 ctxListenE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

Future<void> flow_block_outer__listen() async {
  p('fixture.dart:54:14 flow_block_outer__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:59:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_block_outer__awaitfor() async {
  p('fixture.dart:70:14 flow_block_outer__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:84:14 ctxAwaitC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:94:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:100:14 ctxThenC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:110:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:117:14 ctxListenC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:127:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:132:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:143:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:157:14 ctxAwaitSE');
  var x = ctxSrc;
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

Future<void> flow_block_outer_string__await() async {
  p('fixture.dart:167:14 flow_block_outer_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:173:14 ctxThenSE');
  var x = ctxSrc;
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

Future<void> flow_block_outer_string__then() async {
  p('fixture.dart:183:14 flow_block_outer_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:190:14 ctxListenSE');
  var x = ctxSrc;
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

Future<void> flow_block_outer_string__listen() async {
  p('fixture.dart:200:14 flow_block_outer_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:205:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_block_outer_string__awaitfor() async {
  p('fixture.dart:216:14 flow_block_outer_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc;
    {
      final x = "c20";
      final y = x;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:230:14 ctxAwaitSC');
  var x = "c10";
  {
    final x = ctxSrc;
    final y = x;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:240:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:246:14 ctxThenSC');
  var x = "c10";
  {
    final x = ctxSrc;
    final y = x;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:256:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:263:14 ctxListenSC');
  var x = "c10";
  {
    final x = ctxSrc;
    final y = x;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:273:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:278:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:289:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    {
      final x = ctxSrc;
      final y = x;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer__await': flow_block_outer__await, 'flow_block_outer__then': flow_block_outer__then, 'flow_block_outer__listen': flow_block_outer__listen, 'flow_block_outer__awaitfor': flow_block_outer__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_block_outer_string__await': flow_block_outer_string__await, 'flow_block_outer_string__then': flow_block_outer_string__then, 'flow_block_outer_string__listen': flow_block_outer_string__listen, 'flow_block_outer_string__awaitfor': flow_block_outer_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
