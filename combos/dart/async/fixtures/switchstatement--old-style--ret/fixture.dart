import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_case12__await() async {
  p('fixture.dart:31:14 flow_old_case12__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxThenE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_case12__then() async {
  p('fixture.dart:58:14 flow_old_case12__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_case12__listen() async {
  p('fixture.dart:86:14 flow_old_case12__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:91:68 func-lit');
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
  p('fixture.dart:103:13 ctxListenAE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_case12__listen_async() async {
  p('fixture.dart:123:14 flow_old_case12__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:128:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_old_case12__awaitfor() async {
  p('fixture.dart:140:14 flow_old_case12__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = 40 & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = ctxSrc;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:166:13 ctxAwaitI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_scrutinee__await() async {
  p('fixture.dart:186:14 flow_old_scrutinee__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:193:13 ctxThenI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_scrutinee__then() async {
  p('fixture.dart:213:14 flow_old_scrutinee__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:221:13 ctxListenI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_scrutinee__listen() async {
  p('fixture.dart:241:14 flow_old_scrutinee__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:258:13 ctxListenAI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> flow_old_scrutinee__listen_async() async {
  p('fixture.dart:278:14 flow_old_scrutinee__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_old_scrutinee__awaitfor() async {
  p('fixture.dart:295:14 flow_old_scrutinee__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = ctxSrc & 3;
    final u = 50;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:321:13 ctxAwaitC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:341:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:348:13 ctxThenC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:368:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:376:13 ctxListenC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:396:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:401:68 func-lit');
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
  p('fixture.dart:413:13 ctxListenAC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:433:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:438:68 func-lit');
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
  p('fixture.dart:450:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final s = 40 & 3;
    final u = ctxSrc;
    final k = d() ? s : (d() ? 1 : 3);
    switch (k) {
      case 1:
      case 2:
        x = 10;
        break;
      case 3:
        x = 20;
        break;
      default:
        x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_case12__await': flow_old_case12__await, 'flow_old_case12__then': flow_old_case12__then, 'flow_old_case12__listen': flow_old_case12__listen, 'flow_old_case12__listen_async': flow_old_case12__listen_async, 'flow_old_case12__awaitfor': flow_old_case12__awaitfor, 'flow_old_scrutinee__await': flow_old_scrutinee__await, 'flow_old_scrutinee__then': flow_old_scrutinee__then, 'flow_old_scrutinee__listen': flow_old_scrutinee__listen, 'flow_old_scrutinee__listen_async': flow_old_scrutinee__listen_async, 'flow_old_scrutinee__awaitfor': flow_old_scrutinee__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
