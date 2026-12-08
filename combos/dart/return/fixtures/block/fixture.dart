import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

void flow_block_outer__call() {
  p('fixture.dart:20:6 flow_block_outer__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_block_outer__generic() {
  p('fixture.dart:27:6 flow_block_outer__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

void flow_block_outer__closure() {
  p('fixture.dart:45:6 flow_block_outer__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:48:17 func-lit');
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:66:7 CtxImplE.run');
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    return x;
  }
}

void flow_block_outer__iface() {
  p('fixture.dart:77:6 flow_block_outer__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:88:8 CtxBoxE.run');
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    this.f = x;
  }
}

void flow_block_outer__field() {
  p('fixture.dart:99:6 flow_block_outer__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:108:11 ctxElemE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return <int>[x];
}

void flow_block_outer__elem() {
  p('fixture.dart:118:6 flow_block_outer__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:126:5 ctxCallC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:136:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:143:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:150:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:161:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:164:17 func-lit');
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:182:7 CtxImplC.run');
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:193:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:204:8 CtxBoxC.run');
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:215:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:224:11 ctxElemC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:234:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer__call': flow_block_outer__call, 'flow_block_outer__generic': flow_block_outer__generic, 'flow_block_outer__closure': flow_block_outer__closure, 'flow_block_outer__iface': flow_block_outer__iface, 'flow_block_outer__field': flow_block_outer__field, 'flow_block_outer__elem': flow_block_outer__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
