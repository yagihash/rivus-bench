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
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_case1__await() async {
  p('fixture.dart:31:14 flow_cont_case1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:38:13 ctxThenE');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_case1__then() async {
  p('fixture.dart:58:14 flow_cont_case1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_case1__listen() async {
  p('fixture.dart:86:14 flow_cont_case1__listen');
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

Future<void> flow_cont_case1__awaitfor() async {
  p('fixture.dart:103:14 flow_cont_case1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = ctxSrc;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:129:13 ctxAwaitI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_cond__await() async {
  p('fixture.dart:149:14 flow_cont_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:156:13 ctxThenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_cond__then() async {
  p('fixture.dart:176:14 flow_cont_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:184:13 ctxListenI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> flow_cont_cond__listen() async {
  p('fixture.dart:204:14 flow_cont_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:209:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_cont_cond__awaitfor() async {
  p('fixture.dart:221:14 flow_cont_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:247:13 ctxAwaitC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:267:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:274:13 ctxThenC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:294:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:302:13 ctxListenC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:322:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:327:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:339:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cont_case1__await': flow_cont_case1__await, 'flow_cont_case1__then': flow_cont_case1__then, 'flow_cont_case1__listen': flow_cont_case1__listen, 'flow_cont_case1__awaitfor': flow_cont_case1__awaitfor, 'flow_cont_cond__await': flow_cont_cond__await, 'flow_cont_cond__then': flow_cont_cond__then, 'flow_cont_cond__listen': flow_cont_cond__listen, 'flow_cont_cond__awaitfor': flow_cont_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
