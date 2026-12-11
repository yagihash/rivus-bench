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
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__call() {
  p('fixture.dart:22:6 flow_objpat_getter__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_objpat_getter__generic() {
  p('fixture.dart:28:6 flow_objpat_getter__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenI');
  final int ctxSrc = ctxP;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__file() {
  p('fixture.dart:44:6 flow_objpat_getter__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_objpat_getter__pkg() {
  p('fixture.dart:50:6 flow_objpat_getter__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_objpat_getter__closure() {
  p('fixture.dart:56:6 flow_objpat_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplI.run');
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

void flow_objpat_getter__iface() {
  p('fixture.dart:85:6 flow_objpat_getter__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_objpat_getter__field() {
  p('fixture.dart:96:6 flow_objpat_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__elem() {
  p('fixture.dart:109:6 flow_objpat_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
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
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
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
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplC.run');
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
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
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:217:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxCallSI(String ctxSrc) {
  p('fixture.dart:229:6 ctxCallSI');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void flow_objpat_getter_string__call() {
  p('fixture.dart:238:6 flow_objpat_getter_string__call');
  final ctxS = sourceString();
  ctxCallSI(ctxS);
}

void flow_objpat_getter_string__generic() {
  p('fixture.dart:244:6 flow_objpat_getter_string__generic');
  final ctxS = sourceString();
  ctxGenSI(ctxS);
}

void ctxGenSI<T extends String>(T ctxP) {
  p('fixture.dart:250:6 ctxGenSI');
  final String ctxSrc = ctxP;
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void flow_objpat_getter_string__file() {
  p('fixture.dart:260:6 flow_objpat_getter_string__file');
  final ctxS = sourceString();
  ctxFileSI(ctxS);
}

void flow_objpat_getter_string__pkg() {
  p('fixture.dart:266:6 flow_objpat_getter_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSI(ctxS);
}

void flow_objpat_getter_string__closure() {
  p('fixture.dart:272:6 flow_objpat_getter_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    final l = ["c10", ctxSrc];
    final u = "c30";
    if (l case List(last: var v)) {
      sinkString(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerSI {
  void run(String src);
}

class CtxImplSI implements CtxRunnerSI {
  void run(String ctxSrc) {
    p('fixture.dart:291:8 CtxImplSI.run');
    final l = ["c10", ctxSrc];
    final u = "c30";
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

void flow_objpat_getter_string__iface() {
  p('fixture.dart:301:6 flow_objpat_getter_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSI ctxR = CtxImplSI();
  ctxR.run(ctxS);
}

class CtxBoxSI {
  String f = "";
}

void flow_objpat_getter_string__field() {
  p('fixture.dart:312:6 flow_objpat_getter_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void flow_objpat_getter_string__elem() {
  p('fixture.dart:325:6 flow_objpat_getter_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctrl_2__call() {
  p('fixture.dart:346:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:352:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:358:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctrl_2__file() {
  p('fixture.dart:368:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:374:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:380:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:383:17 func-lit');
    final l = ["c10", "c20"];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sinkString(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:399:8 CtxImplSC.run');
    final l = ["c10", "c20"];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

void ctrl_2__iface() {
  p('fixture.dart:409:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:420:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctrl_2__elem() {
  p('fixture.dart:433:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:446:8 CtxMixinI.run');
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

class CtxHostI with CtxMixinI {}

void flow_objpat_getter__mixin() {
  p('fixture.dart:458:6 flow_objpat_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:466:8 CtxMixinC.run');
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:478:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSI {
  void run(String ctxSrc) {
    p('fixture.dart:486:8 CtxMixinSI.run');
    final l = ["c10", ctxSrc];
    final u = "c30";
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

class CtxHostSI with CtxMixinSI {}

void flow_objpat_getter_string__mixin() {
  p('fixture.dart:498:6 flow_objpat_getter_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSI();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:506:8 CtxMixinSC.run');
    final l = ["c10", "c20"];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sinkString(v);
    }
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:518:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter__call': flow_objpat_getter__call, 'flow_objpat_getter__generic': flow_objpat_getter__generic, 'flow_objpat_getter__file': flow_objpat_getter__file, 'flow_objpat_getter__pkg': flow_objpat_getter__pkg, 'flow_objpat_getter__closure': flow_objpat_getter__closure, 'flow_objpat_getter__iface': flow_objpat_getter__iface, 'flow_objpat_getter__field': flow_objpat_getter__field, 'flow_objpat_getter__elem': flow_objpat_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_objpat_getter_string__call': flow_objpat_getter_string__call, 'flow_objpat_getter_string__generic': flow_objpat_getter_string__generic, 'flow_objpat_getter_string__file': flow_objpat_getter_string__file, 'flow_objpat_getter_string__pkg': flow_objpat_getter_string__pkg, 'flow_objpat_getter_string__closure': flow_objpat_getter_string__closure, 'flow_objpat_getter_string__iface': flow_objpat_getter_string__iface, 'flow_objpat_getter_string__field': flow_objpat_getter_string__field, 'flow_objpat_getter_string__elem': flow_objpat_getter_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_objpat_getter__mixin': flow_objpat_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_objpat_getter_string__mixin': flow_objpat_getter_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
