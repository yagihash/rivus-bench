import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

Future<void> flow_block_outer__await() async {
  p('fixture.dart:21:14 flow_block_outer__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:28:13 ctxThenE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

Future<void> flow_block_outer__then() async {
  p('fixture.dart:38:14 flow_block_outer__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxListenE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

Future<void> flow_block_outer__listen() async {
  p('fixture.dart:56:14 flow_block_outer__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:61:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:73:13 ctxListenAE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

Future<void> flow_block_outer__listen_async() async {
  p('fixture.dart:83:14 flow_block_outer__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_block_outer__awaitfor() async {
  p('fixture.dart:100:14 flow_block_outer__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:116:13 ctxAwaitC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:126:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:133:13 ctxThenC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:143:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxListenC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:161:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:166:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:178:13 ctxListenAC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:188:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:193:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:205:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer__await': flow_block_outer__await, 'flow_block_outer__then': flow_block_outer__then, 'flow_block_outer__listen': flow_block_outer__listen, 'flow_block_outer__listen_async': flow_block_outer__listen_async, 'flow_block_outer__awaitfor': flow_block_outer__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
