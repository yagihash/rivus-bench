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

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxCallE');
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
  p('fixture.dart:35:14 flow_awaitfor_first__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__generic(int a, int b) async* {
  p('fixture.dart:42:13 genflow_awaitfor_first__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__generic() async {
  p('fixture.dart:48:14 flow_awaitfor_first__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:55:13 ctxGenE');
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

Stream<int> genflow_awaitfor_first__file(int a, int b) async* {
  p('fixture.dart:72:13 genflow_awaitfor_first__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__file() async {
  p('fixture.dart:78:14 flow_awaitfor_first__file');
  final ctxS = source();
  final ctxR = await ctxFileE(ctxS);
  sink(ctxR);
}

Future<void> flow_awaitfor_first__pkg() async {
  p('fixture.dart:85:14 flow_awaitfor_first__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__closure(int a, int b) async* {
  p('fixture.dart:92:13 genflow_awaitfor_first__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__closure() async {
  p('fixture.dart:98:14 flow_awaitfor_first__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:101:17 func-lit');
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
  p('fixture.dart:120:13 genflow_awaitfor_first__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:131:15 CtxImplE.run');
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
  p('fixture.dart:148:14 flow_awaitfor_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genflow_awaitfor_first__field(int a, int b) async* {
  p('fixture.dart:156:13 genflow_awaitfor_first__field');
  yield a;
  yield b;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:165:16 CtxBoxE.run');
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
  p('fixture.dart:182:14 flow_awaitfor_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__elem(int a, int b) async* {
  p('fixture.dart:191:13 genflow_awaitfor_first__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:197:19 ctxElemE');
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
  p('fixture.dart:213:14 flow_awaitfor_first__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__call(int a, int b) async* {
  p('fixture.dart:221:13 genflow_awaitfor_cond__call');
  yield a;
  yield b;
}

Future<int> ctxCallI(int ctxSrc) async {
  p('fixture.dart:227:13 ctxCallI');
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
  p('fixture.dart:243:14 flow_awaitfor_cond__call');
  final ctxS = source();
  final ctxR = await ctxCallI(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__generic(int a, int b) async* {
  p('fixture.dart:250:13 genflow_awaitfor_cond__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__generic() async {
  p('fixture.dart:256:14 flow_awaitfor_cond__generic');
  final ctxS = source();
  final ctxR = await ctxGenI(ctxS);
  sink(ctxR);
}

Future<int> ctxGenI<T extends int>(T ctxP) async {
  p('fixture.dart:263:13 ctxGenI');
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

Stream<int> genflow_awaitfor_cond__file(int a, int b) async* {
  p('fixture.dart:280:13 genflow_awaitfor_cond__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__file() async {
  p('fixture.dart:286:14 flow_awaitfor_cond__file');
  final ctxS = source();
  final ctxR = await ctxFileI(ctxS);
  sink(ctxR);
}

Future<void> flow_awaitfor_cond__pkg() async {
  p('fixture.dart:293:14 flow_awaitfor_cond__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__closure(int a, int b) async* {
  p('fixture.dart:300:13 genflow_awaitfor_cond__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__closure() async {
  p('fixture.dart:306:14 flow_awaitfor_cond__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:309:17 func-lit');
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
  p('fixture.dart:328:13 genflow_awaitfor_cond__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerI {
  Future<int> run(int src);
}

class CtxImplI implements CtxRunnerI {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:339:15 CtxImplI.run');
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
  p('fixture.dart:356:14 flow_awaitfor_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genflow_awaitfor_cond__field(int a, int b) async* {
  p('fixture.dart:364:13 genflow_awaitfor_cond__field');
  yield a;
  yield b;
}

class CtxBoxI {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:373:16 CtxBoxI.run');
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
  p('fixture.dart:390:14 flow_awaitfor_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__elem(int a, int b) async* {
  p('fixture.dart:399:13 genflow_awaitfor_cond__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemI(int ctxSrc) async {
  p('fixture.dart:405:19 ctxElemI');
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
  p('fixture.dart:421:14 flow_awaitfor_cond__elem');
  final ctxS = source();
  final ctxE = await ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genctrl_1__call(int a, int b) async* {
  p('fixture.dart:429:13 genctrl_1__call');
  yield a;
  yield b;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:435:13 ctxCallC');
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
  p('fixture.dart:451:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__generic(int a, int b) async* {
  p('fixture.dart:458:13 genctrl_1__generic');
  yield a;
  yield b;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:464:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:471:13 ctxGenC');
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

Stream<int> genctrl_1__file(int a, int b) async* {
  p('fixture.dart:488:13 genctrl_1__file');
  yield a;
  yield b;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:494:14 ctrl_1__file');
  final ctxS = source();
  final ctxR = await ctxFileC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:501:14 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__closure(int a, int b) async* {
  p('fixture.dart:508:13 genctrl_1__closure');
  yield a;
  yield b;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:514:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:517:17 func-lit');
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
  p('fixture.dart:536:13 genctrl_1__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:547:15 CtxImplC.run');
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
  p('fixture.dart:564:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genctrl_1__field(int a, int b) async* {
  p('fixture.dart:572:13 genctrl_1__field');
  yield a;
  yield b;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:581:16 CtxBoxC.run');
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
  p('fixture.dart:598:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genctrl_1__elem(int a, int b) async* {
  p('fixture.dart:607:13 genctrl_1__elem');
  yield a;
  yield b;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:613:19 ctxElemC');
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
  p('fixture.dart:629:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__mixin(int a, int b) async* {
  p('fixture.dart:637:13 genflow_awaitfor_first__mixin');
  yield a;
  yield b;
}

mixin CtxMixinE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:644:15 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_awaitfor_first__mixin() async {
  p('fixture.dart:663:14 flow_awaitfor_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

Stream<int> genflow_awaitfor_cond__mixin(int a, int b) async* {
  p('fixture.dart:671:13 genflow_awaitfor_cond__mixin');
  yield a;
  yield b;
}

mixin CtxMixinI {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:678:15 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

Future<void> flow_awaitfor_cond__mixin() async {
  p('fixture.dart:697:14 flow_awaitfor_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

Stream<int> genctrl_1__mixin(int a, int b) async* {
  p('fixture.dart:705:13 genctrl_1__mixin');
  yield a;
  yield b;
}

mixin CtxMixinC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:712:15 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:731:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__call': flow_awaitfor_first__call, 'flow_awaitfor_first__generic': flow_awaitfor_first__generic, 'flow_awaitfor_first__file': flow_awaitfor_first__file, 'flow_awaitfor_first__pkg': flow_awaitfor_first__pkg, 'flow_awaitfor_first__closure': flow_awaitfor_first__closure, 'flow_awaitfor_first__iface': flow_awaitfor_first__iface, 'flow_awaitfor_first__field': flow_awaitfor_first__field, 'flow_awaitfor_first__elem': flow_awaitfor_first__elem, 'flow_awaitfor_cond__call': flow_awaitfor_cond__call, 'flow_awaitfor_cond__generic': flow_awaitfor_cond__generic, 'flow_awaitfor_cond__file': flow_awaitfor_cond__file, 'flow_awaitfor_cond__pkg': flow_awaitfor_cond__pkg, 'flow_awaitfor_cond__closure': flow_awaitfor_cond__closure, 'flow_awaitfor_cond__iface': flow_awaitfor_cond__iface, 'flow_awaitfor_cond__field': flow_awaitfor_cond__field, 'flow_awaitfor_cond__elem': flow_awaitfor_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_awaitfor_first__mixin': flow_awaitfor_first__mixin, 'flow_awaitfor_cond__mixin': flow_awaitfor_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
