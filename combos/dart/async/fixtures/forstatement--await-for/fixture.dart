import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__await(int a, int b) async* {
  p('fixture.dart:11:13 genflow_awaitfor_first__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__await() async {
  p('fixture.dart:33:14 flow_awaitfor_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Stream<int> genflow_awaitfor_first__then(int a, int b) async* {
  p('fixture.dart:39:13 genflow_awaitfor_first__then');
  yield a;
  yield b;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__then() async {
  p('fixture.dart:61:14 flow_awaitfor_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Stream<int> genflow_awaitfor_first__listen(int a, int b) async* {
  p('fixture.dart:68:13 genflow_awaitfor_first__listen');
  yield a;
  yield b;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:74:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__listen() async {
  p('fixture.dart:90:14 flow_awaitfor_first__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:95:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> genflow_awaitfor_first__awaitfor(int a, int b) async* {
  p('fixture.dart:106:13 genflow_awaitfor_first__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__awaitfor() async {
  p('fixture.dart:112:14 flow_awaitfor_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<int> genflow_awaitfor_cond__await(int a, int b) async* {
  p('fixture.dart:132:13 genflow_awaitfor_cond__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:138:14 ctxAwaitI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__await() async {
  p('fixture.dart:154:14 flow_awaitfor_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Stream<int> genflow_awaitfor_cond__then(int a, int b) async* {
  p('fixture.dart:160:13 genflow_awaitfor_cond__then');
  yield a;
  yield b;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:166:14 ctxThenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__then() async {
  p('fixture.dart:182:14 flow_awaitfor_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Stream<int> genflow_awaitfor_cond__listen(int a, int b) async* {
  p('fixture.dart:189:13 genflow_awaitfor_cond__listen');
  yield a;
  yield b;
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:195:14 ctxListenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__listen() async {
  p('fixture.dart:211:14 flow_awaitfor_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:216:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> genflow_awaitfor_cond__awaitfor(int a, int b) async* {
  p('fixture.dart:227:13 genflow_awaitfor_cond__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__awaitfor() async {
  p('fixture.dart:233:14 flow_awaitfor_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<int> genctrl_1__await(int a, int b) async* {
  p('fixture.dart:253:13 genctrl_1__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:259:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:275:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Stream<int> genctrl_1__then(int a, int b) async* {
  p('fixture.dart:281:13 genctrl_1__then');
  yield a;
  yield b;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:287:14 ctxThenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:303:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Stream<int> genctrl_1__listen(int a, int b) async* {
  p('fixture.dart:310:13 genctrl_1__listen');
  yield a;
  yield b;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:316:14 ctxListenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:332:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:337:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<int> genctrl_1__awaitfor(int a, int b) async* {
  p('fixture.dart:348:13 genctrl_1__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:354:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<String> genflow_awaitfor_first_string__await(String a, String b) async* {
  p('fixture.dart:374:16 genflow_awaitfor_first_string__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:380:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__await() async {
  p('fixture.dart:396:14 flow_awaitfor_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Stream<String> genflow_awaitfor_first_string__then(String a, String b) async* {
  p('fixture.dart:402:16 genflow_awaitfor_first_string__then');
  yield a;
  yield b;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:408:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__then() async {
  p('fixture.dart:424:14 flow_awaitfor_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Stream<String> genflow_awaitfor_first_string__listen(String a, String b) async* {
  p('fixture.dart:431:16 genflow_awaitfor_first_string__listen');
  yield a;
  yield b;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:437:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__listen() async {
  p('fixture.dart:453:14 flow_awaitfor_first_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:458:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> genflow_awaitfor_first_string__awaitfor(String a, String b) async* {
  p('fixture.dart:469:16 genflow_awaitfor_first_string__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__awaitfor() async {
  p('fixture.dart:475:14 flow_awaitfor_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Stream<String> genctrl_2__await(String a, String b) async* {
  p('fixture.dart:495:16 genctrl_2__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:501:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:517:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Stream<String> genctrl_2__then(String a, String b) async* {
  p('fixture.dart:523:16 genctrl_2__then');
  yield a;
  yield b;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:529:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:545:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Stream<String> genctrl_2__listen(String a, String b) async* {
  p('fixture.dart:552:16 genctrl_2__listen');
  yield a;
  yield b;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:558:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:574:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:579:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Stream<String> genctrl_2__awaitfor(String a, String b) async* {
  p('fixture.dart:590:16 genctrl_2__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:596:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__await': flow_awaitfor_first__await, 'flow_awaitfor_first__then': flow_awaitfor_first__then, 'flow_awaitfor_first__listen': flow_awaitfor_first__listen, 'flow_awaitfor_first__awaitfor': flow_awaitfor_first__awaitfor, 'flow_awaitfor_cond__await': flow_awaitfor_cond__await, 'flow_awaitfor_cond__then': flow_awaitfor_cond__then, 'flow_awaitfor_cond__listen': flow_awaitfor_cond__listen, 'flow_awaitfor_cond__awaitfor': flow_awaitfor_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_awaitfor_first_string__await': flow_awaitfor_first_string__await, 'flow_awaitfor_first_string__then': flow_awaitfor_first_string__then, 'flow_awaitfor_first_string__listen': flow_awaitfor_first_string__listen, 'flow_awaitfor_first_string__awaitfor': flow_awaitfor_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
