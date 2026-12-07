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
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void flow_spread_all__call() {
  p('fixture.dart:22:6 flow_spread_all__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_spread_all__generic() {
  p('fixture.dart:28:6 flow_spread_all__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void flow_spread_all__file() {
  p('fixture.dart:44:6 flow_spread_all__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_spread_all__pkg() {
  p('fixture.dart:50:6 flow_spread_all__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_spread_all__closure() {
  p('fixture.dart:56:6 flow_spread_all__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    final a = [ctxSrc];
    final b = [20];
    final u = 30;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  }
}

void flow_spread_all__iface() {
  p('fixture.dart:85:6 flow_spread_all__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_spread_all__field() {
  p('fixture.dart:96:6 flow_spread_all__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void flow_spread_all__elem() {
  p('fixture.dart:109:6 flow_spread_all__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctrl_1__call() {
  p('fixture.dart:130:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:136:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:142:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctrl_1__file() {
  p('fixture.dart:152:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:158:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:164:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:167:17 func-lit');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplC.run');
    final a = [10];
    final b = [20];
    final u = ctxSrc;
    final l = [...a, ...?b];
    sink(l[0] + l[1]);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:193:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:204:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctrl_1__elem() {
  p('fixture.dart:217:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all__call': flow_spread_all__call, 'flow_spread_all__generic': flow_spread_all__generic, 'flow_spread_all__file': flow_spread_all__file, 'flow_spread_all__pkg': flow_spread_all__pkg, 'flow_spread_all__closure': flow_spread_all__closure, 'flow_spread_all__iface': flow_spread_all__iface, 'flow_spread_all__field': flow_spread_all__field, 'flow_spread_all__elem': flow_spread_all__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
