import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__call(int a, int b) async* {
  p('fixture.dart:10:13 genflow_awaitfor_first__call');
  yield a;
  yield b;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_first__call() async {
  p('fixture.dart:32:14 flow_awaitfor_first__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__generic(int a, int b) async* {
  p('fixture.dart:39:13 genflow_awaitfor_first__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__generic() async {
  p('fixture.dart:45:14 flow_awaitfor_first__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:52:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Stream<int> genflow_awaitfor_first__closure(int a, int b) async* {
  p('fixture.dart:69:13 genflow_awaitfor_first__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__closure() async {
  p('fixture.dart:75:14 flow_awaitfor_first__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:78:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__iface(int a, int b) async* {
  p('fixture.dart:97:13 genflow_awaitfor_first__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:108:15 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> flow_awaitfor_first__iface() async {
  p('fixture.dart:125:14 flow_awaitfor_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genflow_awaitfor_first__field(int a, int b) async* {
  p('fixture.dart:133:13 genflow_awaitfor_first__field');
  yield a;
  yield b;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:142:16 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__field(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = x;
  }
}

Future<void> flow_awaitfor_first__field() async {
  p('fixture.dart:159:14 flow_awaitfor_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__elem(int a, int b) async* {
  p('fixture.dart:168:13 genflow_awaitfor_first__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:174:19 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[x];
}

Future<void> flow_awaitfor_first__elem() async {
  p('fixture.dart:190:14 flow_awaitfor_first__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__call(int a, int b) async* {
  p('fixture.dart:198:13 genflow_awaitfor_cond__call');
  yield a;
  yield b;
}

Future<int> ctxCallI(int ctxSrc) async {
  p('fixture.dart:204:13 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_cond__call() async {
  p('fixture.dart:220:14 flow_awaitfor_cond__call');
  final ctxS = source();
  final ctxR = await ctxCallI(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__generic(int a, int b) async* {
  p('fixture.dart:227:13 genflow_awaitfor_cond__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__generic() async {
  p('fixture.dart:233:14 flow_awaitfor_cond__generic');
  final ctxS = source();
  final ctxR = await ctxGenI(ctxS);
  sink(ctxR);
}

Future<int> ctxGenI<T extends int>(T ctxP) async {
  p('fixture.dart:240:13 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Stream<int> genflow_awaitfor_cond__closure(int a, int b) async* {
  p('fixture.dart:257:13 genflow_awaitfor_cond__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__closure() async {
  p('fixture.dart:263:14 flow_awaitfor_cond__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__iface(int a, int b) async* {
  p('fixture.dart:285:13 genflow_awaitfor_cond__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerI {
  Future<int> run(int src);
}

class CtxImplI implements CtxRunnerI {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:296:15 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> flow_awaitfor_cond__iface() async {
  p('fixture.dart:313:14 flow_awaitfor_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genflow_awaitfor_cond__field(int a, int b) async* {
  p('fixture.dart:321:13 genflow_awaitfor_cond__field');
  yield a;
  yield b;
}

class CtxBoxI {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:330:16 CtxBoxI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__field(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = x;
  }
}

Future<void> flow_awaitfor_cond__field() async {
  p('fixture.dart:347:14 flow_awaitfor_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__elem(int a, int b) async* {
  p('fixture.dart:356:13 genflow_awaitfor_cond__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemI(int ctxSrc) async {
  p('fixture.dart:362:19 ctxElemI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[x];
}

Future<void> flow_awaitfor_cond__elem() async {
  p('fixture.dart:378:14 flow_awaitfor_cond__elem');
  final ctxS = source();
  final ctxE = await ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genctrl_1__call(int a, int b) async* {
  p('fixture.dart:386:13 genctrl_1__call');
  yield a;
  yield b;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:392:13 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:408:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__generic(int a, int b) async* {
  p('fixture.dart:415:13 genctrl_1__generic');
  yield a;
  yield b;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:421:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:428:13 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Stream<int> genctrl_1__closure(int a, int b) async* {
  p('fixture.dart:445:13 genctrl_1__closure');
  yield a;
  yield b;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:451:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:454:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genctrl_1__iface(int a, int b) async* {
  p('fixture.dart:473:13 genctrl_1__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:484:15 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:501:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genctrl_1__field(int a, int b) async* {
  p('fixture.dart:509:13 genctrl_1__field');
  yield a;
  yield b;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:518:16 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__field(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = x;
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:535:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genctrl_1__elem(int a, int b) async* {
  p('fixture.dart:544:13 genctrl_1__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:550:19 ctxElemC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[x];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:566:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__call': flow_awaitfor_first__call, 'flow_awaitfor_first__generic': flow_awaitfor_first__generic, 'flow_awaitfor_first__closure': flow_awaitfor_first__closure, 'flow_awaitfor_first__iface': flow_awaitfor_first__iface, 'flow_awaitfor_first__field': flow_awaitfor_first__field, 'flow_awaitfor_first__elem': flow_awaitfor_first__elem, 'flow_awaitfor_cond__call': flow_awaitfor_cond__call, 'flow_awaitfor_cond__generic': flow_awaitfor_cond__generic, 'flow_awaitfor_cond__closure': flow_awaitfor_cond__closure, 'flow_awaitfor_cond__iface': flow_awaitfor_cond__iface, 'flow_awaitfor_cond__field': flow_awaitfor_cond__field, 'flow_awaitfor_cond__elem': flow_awaitfor_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
