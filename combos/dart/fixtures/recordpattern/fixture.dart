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
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__call() {
  p('fixture.dart:21:6 flow_recpat_named__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_recpat_named__generic() {
  p('fixture.dart:27:6 flow_recpat_named__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:33:6 ctxGenE');
  final int ctxSrc = ctxP;
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__file() {
  p('fixture.dart:42:6 flow_recpat_named__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_recpat_named__pkg() {
  p('fixture.dart:48:6 flow_recpat_named__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_recpat_named__closure() {
  p('fixture.dart:54:6 flow_recpat_named__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    sink(b);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:72:8 CtxImplE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    sink(b);
  }
}

void flow_recpat_named__iface() {
  p('fixture.dart:81:6 flow_recpat_named__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_recpat_named__field() {
  p('fixture.dart:92:6 flow_recpat_named__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named__elem() {
  p('fixture.dart:104:6 flow_recpat_named__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:115:6 ctxCallC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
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
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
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
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    sink(b);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:174:8 CtxImplC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    sink(b);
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
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctrl_1__elem() {
  p('fixture.dart:206:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:217:6 ctxCallSE');
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void flow_recpat_named_string__call() {
  p('fixture.dart:225:6 flow_recpat_named_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_recpat_named_string__generic() {
  p('fixture.dart:231:6 flow_recpat_named_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:237:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void flow_recpat_named_string__file() {
  p('fixture.dart:246:6 flow_recpat_named_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_recpat_named_string__pkg() {
  p('fixture.dart:252:6 flow_recpat_named_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_recpat_named_string__closure() {
  p('fixture.dart:258:6 flow_recpat_named_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:261:17 func-lit');
    final r = ("c10", x: ctxSrc);
    final u = "c30";
    var (_, x: b) = r;
    sinkString(b);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:276:8 CtxImplSE.run');
    final r = ("c10", x: ctxSrc);
    final u = "c30";
    var (_, x: b) = r;
    sinkString(b);
  }
}

void flow_recpat_named_string__iface() {
  p('fixture.dart:285:6 flow_recpat_named_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_recpat_named_string__field() {
  p('fixture.dart:296:6 flow_recpat_named_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void flow_recpat_named_string__elem() {
  p('fixture.dart:308:6 flow_recpat_named_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:319:6 ctxCallSC');
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}

void ctrl_2__call() {
  p('fixture.dart:327:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:333:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:339:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}

void ctrl_2__file() {
  p('fixture.dart:348:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:354:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:360:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:363:17 func-lit');
    final r = ("c10", x: "c20");
    final u = ctxSrc;
    var (_, x: b) = r;
    sinkString(b);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:378:8 CtxImplSC.run');
    final r = ("c10", x: "c20");
    final u = ctxSrc;
    var (_, x: b) = r;
    sinkString(b);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:387:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:398:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}

void ctrl_2__elem() {
  p('fixture.dart:410:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:422:8 CtxMixinE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    sink(b);
  }
}

class CtxHostE with CtxMixinE {}

void flow_recpat_named__mixin() {
  p('fixture.dart:433:6 flow_recpat_named__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:441:8 CtxMixinC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    sink(b);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:452:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:460:8 CtxMixinSE.run');
    final r = ("c10", x: ctxSrc);
    final u = "c30";
    var (_, x: b) = r;
    sinkString(b);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_recpat_named_string__mixin() {
  p('fixture.dart:471:6 flow_recpat_named_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:479:8 CtxMixinSC.run');
    final r = ("c10", x: "c20");
    final u = ctxSrc;
    var (_, x: b) = r;
    sinkString(b);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:490:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_recpat_named__call': flow_recpat_named__call, 'flow_recpat_named__generic': flow_recpat_named__generic, 'flow_recpat_named__file': flow_recpat_named__file, 'flow_recpat_named__pkg': flow_recpat_named__pkg, 'flow_recpat_named__closure': flow_recpat_named__closure, 'flow_recpat_named__iface': flow_recpat_named__iface, 'flow_recpat_named__field': flow_recpat_named__field, 'flow_recpat_named__elem': flow_recpat_named__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_recpat_named_string__call': flow_recpat_named_string__call, 'flow_recpat_named_string__generic': flow_recpat_named_string__generic, 'flow_recpat_named_string__file': flow_recpat_named_string__file, 'flow_recpat_named_string__pkg': flow_recpat_named_string__pkg, 'flow_recpat_named_string__closure': flow_recpat_named_string__closure, 'flow_recpat_named_string__iface': flow_recpat_named_string__iface, 'flow_recpat_named_string__field': flow_recpat_named_string__field, 'flow_recpat_named_string__elem': flow_recpat_named_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_recpat_named__mixin': flow_recpat_named__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_recpat_named_string__mixin': flow_recpat_named_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
