import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:13:3 sameg');
  return v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__call() {
  p('fixture.dart:27:6 flow_ref_call__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_ref_call__generic() {
  p('fixture.dart:33:6 flow_ref_call__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__file() {
  p('fixture.dart:49:6 flow_ref_call__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_ref_call__pkg() {
  p('fixture.dart:55:6 flow_ref_call__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_ref_call__closure() {
  p('fixture.dart:61:6 flow_ref_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:64:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

void flow_ref_call__iface() {
  p('fixture.dart:90:6 flow_ref_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_ref_call__field() {
  p('fixture.dart:101:6 flow_ref_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__elem() {
  p('fixture.dart:114:6 flow_ref_call__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:126:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:135:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:141:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:147:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:157:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:163:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:169:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:188:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:198:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:209:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:222:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__call': flow_ref_call__call, 'flow_ref_call__generic': flow_ref_call__generic, 'flow_ref_call__file': flow_ref_call__file, 'flow_ref_call__pkg': flow_ref_call__pkg, 'flow_ref_call__closure': flow_ref_call__closure, 'flow_ref_call__iface': flow_ref_call__iface, 'flow_ref_call__field': flow_ref_call__field, 'flow_ref_call__elem': flow_ref_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
