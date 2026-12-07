import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallI(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__call() {
  p('fixture.dart:23:6 flow_joined__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_joined__generic() {
  p('fixture.dart:29:6 flow_joined__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__file() {
  p('fixture.dart:46:6 flow_joined__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_joined__pkg() {
  p('fixture.dart:52:6 flow_joined__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_joined__closure() {
  p('fixture.dart:58:6 flow_joined__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:78:8 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

void flow_joined__iface() {
  p('fixture.dart:89:6 flow_joined__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_joined__field() {
  p('fixture.dart:100:6 flow_joined__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__elem() {
  p('fixture.dart:114:6 flow_joined__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:127:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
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
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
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
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:192:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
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
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:228:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__call': flow_joined__call, 'flow_joined__generic': flow_joined__generic, 'flow_joined__file': flow_joined__file, 'flow_joined__pkg': flow_joined__pkg, 'flow_joined__closure': flow_joined__closure, 'flow_joined__iface': flow_joined__iface, 'flow_joined__field': flow_joined__field, 'flow_joined__elem': flow_joined__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
