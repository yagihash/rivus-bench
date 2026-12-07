import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void flow_block_outer__call() {
  p('fixture.dart:23:6 flow_block_outer__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_block_outer__generic() {
  p('fixture.dart:29:6 flow_block_outer__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void flow_block_outer__file() {
  p('fixture.dart:46:6 flow_block_outer__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_block_outer__pkg() {
  p('fixture.dart:52:6 flow_block_outer__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_block_outer__closure() {
  p('fixture.dart:58:6 flow_block_outer__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:78:8 CtxImplE.run');
    var x = ctxSrc;
    {
      final x = 20;
      final y = x;
    }
    sink(x);
  }
}

void flow_block_outer__iface() {
  p('fixture.dart:89:6 flow_block_outer__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_block_outer__field() {
  p('fixture.dart:100:6 flow_block_outer__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void flow_block_outer__elem() {
  p('fixture.dart:114:6 flow_block_outer__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:127:6 ctxCallC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:137:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:143:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:149:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:160:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:166:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:172:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:175:17 func-lit');
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:192:8 CtxImplC.run');
    var x = 10;
    {
      final x = ctxSrc;
      final y = x;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:203:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:214:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:228:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_block_outer__call': flow_block_outer__call, 'flow_block_outer__generic': flow_block_outer__generic, 'flow_block_outer__file': flow_block_outer__file, 'flow_block_outer__pkg': flow_block_outer__pkg, 'flow_block_outer__closure': flow_block_outer__closure, 'flow_block_outer__iface': flow_block_outer__iface, 'flow_block_outer__field': flow_block_outer__field, 'flow_block_outer__elem': flow_block_outer__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
