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
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void flow_for_pattern_bind__call() {
  p('fixture.dart:21:6 flow_for_pattern_bind__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_for_pattern_bind__generic() {
  p('fixture.dart:27:6 flow_for_pattern_bind__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:33:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void flow_for_pattern_bind__file() {
  p('fixture.dart:42:6 flow_for_pattern_bind__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_for_pattern_bind__pkg() {
  p('fixture.dart:48:6 flow_for_pattern_bind__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_for_pattern_bind__closure() {
  p('fixture.dart:54:6 flow_for_pattern_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:72:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

void flow_for_pattern_bind__iface() {
  p('fixture.dart:81:6 flow_for_pattern_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_for_pattern_bind__field() {
  p('fixture.dart:92:6 flow_for_pattern_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void flow_for_pattern_bind__elem() {
  p('fixture.dart:104:6 flow_for_pattern_bind__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:115:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctrl_1__call() {
  p('fixture.dart:123:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:129:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:135:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctrl_1__file() {
  p('fixture.dart:144:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:150:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:156:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:159:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:174:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
    sink(l[0]);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:183:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:194:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

void ctrl_1__elem() {
  p('fixture.dart:206:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final l = [for (var (x, y) = (a, 0); y < 1; y++) x];
  sink(l[0]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_pattern_bind__call': flow_for_pattern_bind__call, 'flow_for_pattern_bind__generic': flow_for_pattern_bind__generic, 'flow_for_pattern_bind__file': flow_for_pattern_bind__file, 'flow_for_pattern_bind__pkg': flow_for_pattern_bind__pkg, 'flow_for_pattern_bind__closure': flow_for_pattern_bind__closure, 'flow_for_pattern_bind__iface': flow_for_pattern_bind__iface, 'flow_for_pattern_bind__field': flow_for_pattern_bind__field, 'flow_for_pattern_bind__elem': flow_for_pattern_bind__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
