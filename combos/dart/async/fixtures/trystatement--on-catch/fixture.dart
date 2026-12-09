import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__await() async {
  p('fixture.dart:26:14 flow_thrown_param__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxThenE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__then() async {
  p('fixture.dart:47:14 flow_thrown_param__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxListenE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__listen() async {
  p('fixture.dart:69:14 flow_thrown_param__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_thrown_param__awaitfor() async {
  p('fixture.dart:80:14 flow_thrown_param__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:99:14 ctxAwaitI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_cond__await() async {
  p('fixture.dart:114:14 flow_thrown_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_cond__then() async {
  p('fixture.dart:135:14 flow_thrown_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:142:14 ctxListenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_cond__listen() async {
  p('fixture.dart:157:14 flow_thrown_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_thrown_cond__awaitfor() async {
  p('fixture.dart:168:14 flow_thrown_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:187:14 ctxAwaitC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:202:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:208:14 ctxThenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:223:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxListenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:245:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:256:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxAwaitSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__await() async {
  p('fixture.dart:290:14 flow_thrown_param_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:296:14 ctxThenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__then() async {
  p('fixture.dart:311:14 flow_thrown_param_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:318:14 ctxListenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__listen() async {
  p('fixture.dart:333:14 flow_thrown_param_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_thrown_param_string__awaitfor() async {
  p('fixture.dart:344:14 flow_thrown_param_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = "c40";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:363:14 ctxAwaitSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:378:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:384:14 ctxThenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:399:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:406:14 ctxListenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:421:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:432:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c20";
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__await': flow_thrown_param__await, 'flow_thrown_param__then': flow_thrown_param__then, 'flow_thrown_param__listen': flow_thrown_param__listen, 'flow_thrown_param__awaitfor': flow_thrown_param__awaitfor, 'flow_thrown_cond__await': flow_thrown_cond__await, 'flow_thrown_cond__then': flow_thrown_cond__then, 'flow_thrown_cond__listen': flow_thrown_cond__listen, 'flow_thrown_cond__awaitfor': flow_thrown_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_thrown_param_string__await': flow_thrown_param_string__await, 'flow_thrown_param_string__then': flow_thrown_param_string__then, 'flow_thrown_param_string__listen': flow_thrown_param_string__listen, 'flow_thrown_param_string__awaitfor': flow_thrown_param_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
