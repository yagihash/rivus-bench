import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_then__await() async {
  p('fixture.dart:27:14 flow_chain_then__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:34:13 ctxThenE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_then__then() async {
  p('fixture.dart:50:14 flow_chain_then__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxListenE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_then__listen() async {
  p('fixture.dart:74:14 flow_chain_then__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:79:68 func-lit');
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
  p('fixture.dart:91:13 ctxListenAE');
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_then__listen_async() async {
  p('fixture.dart:107:14 flow_chain_then__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:112:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_chain_then__awaitfor() async {
  p('fixture.dart:124:14 flow_chain_then__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final c = 40;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = ctxSrc;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:146:13 ctxAwaitI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_cond__await() async {
  p('fixture.dart:162:14 flow_chain_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:169:13 ctxThenI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_cond__then() async {
  p('fixture.dart:185:14 flow_chain_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:193:13 ctxListenI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_cond__listen() async {
  p('fixture.dart:209:14 flow_chain_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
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
  p('fixture.dart:226:13 ctxListenAI');
  int x;
  final c = ctxSrc;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> flow_chain_cond__listen_async() async {
  p('fixture.dart:242:14 flow_chain_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_chain_cond__awaitfor() async {
  p('fixture.dart:259:14 flow_chain_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final c = ctxSrc;
    final c2 = 50;
    final u = 60;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:281:13 ctxAwaitC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:297:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:304:13 ctxThenC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:320:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:328:13 ctxListenC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:344:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:349:68 func-lit');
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
  p('fixture.dart:361:13 ctxListenAC');
  int x;
  final c = 40;
  final c2 = 50;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:377:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:382:68 func-lit');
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
  p('fixture.dart:394:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int x;
    final c = 40;
    final c2 = 50;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 10;
    } else if (c2 >= 0 && d()) {
      x = 20;
    } else {
      x = 30;
    }
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_chain_then__await': flow_chain_then__await, 'flow_chain_then__then': flow_chain_then__then, 'flow_chain_then__listen': flow_chain_then__listen, 'flow_chain_then__listen_async': flow_chain_then__listen_async, 'flow_chain_then__awaitfor': flow_chain_then__awaitfor, 'flow_chain_cond__await': flow_chain_cond__await, 'flow_chain_cond__then': flow_chain_cond__then, 'flow_chain_cond__listen': flow_chain_cond__listen, 'flow_chain_cond__listen_async': flow_chain_cond__listen_async, 'flow_chain_cond__awaitfor': flow_chain_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
