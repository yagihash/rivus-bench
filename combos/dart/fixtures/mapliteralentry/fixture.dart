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
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_value__call() {
  p('fixture.dart:22:6 flow_entry_value__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_entry_value__generic() {
  p('fixture.dart:28:6 flow_entry_value__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_value__file() {
  p('fixture.dart:44:6 flow_entry_value__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_entry_value__pkg() {
  p('fixture.dart:50:6 flow_entry_value__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_entry_value__closure() {
  p('fixture.dart:56:6 flow_entry_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

void flow_entry_value__iface() {
  p('fixture.dart:85:6 flow_entry_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_entry_value__field() {
  p('fixture.dart:96:6 flow_entry_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_value__elem() {
  p('fixture.dart:109:6 flow_entry_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_lookup__call() {
  p('fixture.dart:130:6 flow_entry_lookup__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_entry_lookup__generic() {
  p('fixture.dart:136:6 flow_entry_lookup__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:142:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_lookup__file() {
  p('fixture.dart:152:6 flow_entry_lookup__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_entry_lookup__pkg() {
  p('fixture.dart:158:6 flow_entry_lookup__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_entry_lookup__closure() {
  p('fixture.dart:164:6 flow_entry_lookup__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:167:17 func-lit');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplI.run');
    final u = 30;
    final a = 10;
    final k = ctxSrc;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

void flow_entry_lookup__iface() {
  p('fixture.dart:193:6 flow_entry_lookup__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_entry_lookup__field() {
  p('fixture.dart:204:6 flow_entry_lookup__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void flow_entry_lookup__elem() {
  p('fixture.dart:217:6 flow_entry_lookup__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:229:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctrl_1__call() {
  p('fixture.dart:238:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:244:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:250:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctrl_1__file() {
  p('fixture.dart:260:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:266:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:272:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final k = 20;
    final m = {0: a, 1: 0};
    sink(m[k & 1] ?? -5);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:301:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:312:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctrl_1__elem() {
  p('fixture.dart:325:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

final Map<String, dynamic Function()> flowVariants = {'flow_entry_value__call': flow_entry_value__call, 'flow_entry_value__generic': flow_entry_value__generic, 'flow_entry_value__file': flow_entry_value__file, 'flow_entry_value__pkg': flow_entry_value__pkg, 'flow_entry_value__closure': flow_entry_value__closure, 'flow_entry_value__iface': flow_entry_value__iface, 'flow_entry_value__field': flow_entry_value__field, 'flow_entry_value__elem': flow_entry_value__elem, 'flow_entry_lookup__call': flow_entry_lookup__call, 'flow_entry_lookup__generic': flow_entry_lookup__generic, 'flow_entry_lookup__file': flow_entry_lookup__file, 'flow_entry_lookup__pkg': flow_entry_lookup__pkg, 'flow_entry_lookup__closure': flow_entry_lookup__closure, 'flow_entry_lookup__iface': flow_entry_lookup__iface, 'flow_entry_lookup__field': flow_entry_lookup__field, 'flow_entry_lookup__elem': flow_entry_lookup__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
