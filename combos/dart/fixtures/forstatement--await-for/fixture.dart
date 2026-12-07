import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__call(int a, int b) async* {
  p('fixture.dart:13:13 genflow_awaitfor_first__call');
  yield a;
  yield b;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxCallE');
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
  sink(x);
}

Future<void> flow_awaitfor_first__call() async {
  p('fixture.dart:35:14 flow_awaitfor_first__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Stream<int> genflow_awaitfor_first__generic(int a, int b) async* {
  p('fixture.dart:41:13 genflow_awaitfor_first__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__generic() async {
  p('fixture.dart:47:14 flow_awaitfor_first__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:53:14 ctxGenE');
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
  sink(x);
}

Stream<int> genflow_awaitfor_first__file(int a, int b) async* {
  p('fixture.dart:70:13 genflow_awaitfor_first__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__file() async {
  p('fixture.dart:76:14 flow_awaitfor_first__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_awaitfor_first__pkg() async {
  p('fixture.dart:82:14 flow_awaitfor_first__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Stream<int> genflow_awaitfor_first__closure(int a, int b) async* {
  p('fixture.dart:88:13 genflow_awaitfor_first__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__closure() async {
  p('fixture.dart:94:14 flow_awaitfor_first__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:97:17 func-lit');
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
    sink(x);
  };
  await ctxCl();
}

Stream<int> genflow_awaitfor_first__iface(int a, int b) async* {
  p('fixture.dart:115:13 genflow_awaitfor_first__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:126:16 CtxImplE.run');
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
    sink(x);
  }
}

Future<void> flow_awaitfor_first__iface() async {
  p('fixture.dart:143:14 flow_awaitfor_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Stream<int> genflow_awaitfor_first__field(int a, int b) async* {
  p('fixture.dart:150:13 genflow_awaitfor_first__field');
  yield a;
  yield b;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_awaitfor_first__field() async {
  p('fixture.dart:160:14 flow_awaitfor_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

Stream<int> genflow_awaitfor_first__elem(int a, int b) async* {
  p('fixture.dart:180:13 genflow_awaitfor_first__elem');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__elem() async {
  p('fixture.dart:186:14 flow_awaitfor_first__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

Stream<int> genflow_awaitfor_cond__call(int a, int b) async* {
  p('fixture.dart:205:13 genflow_awaitfor_cond__call');
  yield a;
  yield b;
}

Future<void> ctxCallI(int ctxSrc) async {
  p('fixture.dart:211:14 ctxCallI');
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
  sink(x);
}

Future<void> flow_awaitfor_cond__call() async {
  p('fixture.dart:227:14 flow_awaitfor_cond__call');
  final ctxS = source();
  await ctxCallI(ctxS);
}

Stream<int> genflow_awaitfor_cond__generic(int a, int b) async* {
  p('fixture.dart:233:13 genflow_awaitfor_cond__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__generic() async {
  p('fixture.dart:239:14 flow_awaitfor_cond__generic');
  final ctxS = source();
  await ctxGenI(ctxS);
}

Future<void> ctxGenI<T extends int>(T ctxP) async {
  p('fixture.dart:245:14 ctxGenI');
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
  sink(x);
}

Stream<int> genflow_awaitfor_cond__file(int a, int b) async* {
  p('fixture.dart:262:13 genflow_awaitfor_cond__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__file() async {
  p('fixture.dart:268:14 flow_awaitfor_cond__file');
  final ctxS = source();
  await ctxFileI(ctxS);
}

Future<void> flow_awaitfor_cond__pkg() async {
  p('fixture.dart:274:14 flow_awaitfor_cond__pkg');
  final ctxS = source();
  await carrier.ctxPkgI(ctxS);
}

Stream<int> genflow_awaitfor_cond__closure(int a, int b) async* {
  p('fixture.dart:280:13 genflow_awaitfor_cond__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__closure() async {
  p('fixture.dart:286:14 flow_awaitfor_cond__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:289:17 func-lit');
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
    sink(x);
  };
  await ctxCl();
}

Stream<int> genflow_awaitfor_cond__iface(int a, int b) async* {
  p('fixture.dart:307:13 genflow_awaitfor_cond__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerI {
  Future<void> run(int src);
}

class CtxImplI implements CtxRunnerI {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:318:16 CtxImplI.run');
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
    sink(x);
  }
}

Future<void> flow_awaitfor_cond__iface() async {
  p('fixture.dart:335:14 flow_awaitfor_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  await ctxR.run(ctxS);
}

Stream<int> genflow_awaitfor_cond__field(int a, int b) async* {
  p('fixture.dart:342:13 genflow_awaitfor_cond__field');
  yield a;
  yield b;
}

class CtxBoxI {
  int f = 0;
}

Future<void> flow_awaitfor_cond__field() async {
  p('fixture.dart:352:14 flow_awaitfor_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

Stream<int> genflow_awaitfor_cond__elem(int a, int b) async* {
  p('fixture.dart:372:13 genflow_awaitfor_cond__elem');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__elem() async {
  p('fixture.dart:378:14 flow_awaitfor_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

Stream<int> genctrl_1__call(int a, int b) async* {
  p('fixture.dart:397:13 genctrl_1__call');
  yield a;
  yield b;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:403:14 ctxCallC');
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
  sink(x);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:419:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Stream<int> genctrl_1__generic(int a, int b) async* {
  p('fixture.dart:425:13 genctrl_1__generic');
  yield a;
  yield b;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:431:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:437:14 ctxGenC');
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
  sink(x);
}

Stream<int> genctrl_1__file(int a, int b) async* {
  p('fixture.dart:454:13 genctrl_1__file');
  yield a;
  yield b;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:460:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:466:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Stream<int> genctrl_1__closure(int a, int b) async* {
  p('fixture.dart:472:13 genctrl_1__closure');
  yield a;
  yield b;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:478:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:481:17 func-lit');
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
    sink(x);
  };
  await ctxCl();
}

Stream<int> genctrl_1__iface(int a, int b) async* {
  p('fixture.dart:499:13 genctrl_1__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:510:16 CtxImplC.run');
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
    sink(x);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:527:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Stream<int> genctrl_1__field(int a, int b) async* {
  p('fixture.dart:534:13 genctrl_1__field');
  yield a;
  yield b;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:544:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

Stream<int> genctrl_1__elem(int a, int b) async* {
  p('fixture.dart:564:13 genctrl_1__elem');
  yield a;
  yield b;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:570:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__call': flow_awaitfor_first__call, 'flow_awaitfor_first__generic': flow_awaitfor_first__generic, 'flow_awaitfor_first__file': flow_awaitfor_first__file, 'flow_awaitfor_first__pkg': flow_awaitfor_first__pkg, 'flow_awaitfor_first__closure': flow_awaitfor_first__closure, 'flow_awaitfor_first__iface': flow_awaitfor_first__iface, 'flow_awaitfor_first__field': flow_awaitfor_first__field, 'flow_awaitfor_first__elem': flow_awaitfor_first__elem, 'flow_awaitfor_cond__call': flow_awaitfor_cond__call, 'flow_awaitfor_cond__generic': flow_awaitfor_cond__generic, 'flow_awaitfor_cond__file': flow_awaitfor_cond__file, 'flow_awaitfor_cond__pkg': flow_awaitfor_cond__pkg, 'flow_awaitfor_cond__closure': flow_awaitfor_cond__closure, 'flow_awaitfor_cond__iface': flow_awaitfor_cond__iface, 'flow_awaitfor_cond__field': flow_awaitfor_cond__field, 'flow_awaitfor_cond__elem': flow_awaitfor_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
