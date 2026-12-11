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
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__call() {
  p('fixture.dart:20:6 flow_list_earlier_declarator__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_list_earlier_declarator__generic() {
  p('fixture.dart:26:6 flow_list_earlier_declarator__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__file() {
  p('fixture.dart:40:6 flow_list_earlier_declarator__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_list_earlier_declarator__pkg() {
  p('fixture.dart:46:6 flow_list_earlier_declarator__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_list_earlier_declarator__closure() {
  p('fixture.dart:52:6 flow_list_earlier_declarator__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:55:17 func-lit');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:69:8 CtxImplE.run');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  }
}

void flow_list_earlier_declarator__iface() {
  p('fixture.dart:77:6 flow_list_earlier_declarator__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_list_earlier_declarator__field() {
  p('fixture.dart:88:6 flow_list_earlier_declarator__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__elem() {
  p('fixture.dart:99:6 flow_list_earlier_declarator__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:109:6 ctxCallC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__call() {
  p('fixture.dart:116:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:122:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:128:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__file() {
  p('fixture.dart:136:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:142:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:148:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:151:17 func-lit');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:165:8 CtxImplC.run');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:173:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:184:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__elem() {
  p('fixture.dart:195:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:205:6 ctxCallSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void flow_list_earlier_declarator_string__call() {
  p('fixture.dart:212:6 flow_list_earlier_declarator_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_list_earlier_declarator_string__generic() {
  p('fixture.dart:218:6 flow_list_earlier_declarator_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:224:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void flow_list_earlier_declarator_string__file() {
  p('fixture.dart:232:6 flow_list_earlier_declarator_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_list_earlier_declarator_string__pkg() {
  p('fixture.dart:238:6 flow_list_earlier_declarator_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_list_earlier_declarator_string__closure() {
  p('fixture.dart:244:6 flow_list_earlier_declarator_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final u = "c30";
    var x = ctxSrc, y = x + "c20";
    sinkString(y);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:261:8 CtxImplSE.run');
    final u = "c30";
    var x = ctxSrc, y = x + "c20";
    sinkString(y);
  }
}

void flow_list_earlier_declarator_string__iface() {
  p('fixture.dart:269:6 flow_list_earlier_declarator_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_list_earlier_declarator_string__field() {
  p('fixture.dart:280:6 flow_list_earlier_declarator_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void flow_list_earlier_declarator_string__elem() {
  p('fixture.dart:291:6 flow_list_earlier_declarator_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:301:6 ctxCallSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

void ctrl_2__call() {
  p('fixture.dart:308:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:314:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:320:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

void ctrl_2__file() {
  p('fixture.dart:328:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:334:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:340:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:343:17 func-lit');
    final u = ctxSrc;
    var x = "c10", y = x + "c20";
    sinkString(y);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:357:8 CtxImplSC.run');
    final u = ctxSrc;
    var x = "c10", y = x + "c20";
    sinkString(y);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:365:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:376:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

void ctrl_2__elem() {
  p('fixture.dart:387:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:398:8 CtxMixinE.run');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  }
}

class CtxHostE with CtxMixinE {}

void flow_list_earlier_declarator__mixin() {
  p('fixture.dart:408:6 flow_list_earlier_declarator__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:416:8 CtxMixinC.run');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:426:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:434:8 CtxMixinSE.run');
    final u = "c30";
    var x = ctxSrc, y = x + "c20";
    sinkString(y);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_list_earlier_declarator_string__mixin() {
  p('fixture.dart:444:6 flow_list_earlier_declarator_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:452:8 CtxMixinSC.run');
    final u = ctxSrc;
    var x = "c10", y = x + "c20";
    sinkString(y);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:462:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__call': flow_list_earlier_declarator__call, 'flow_list_earlier_declarator__generic': flow_list_earlier_declarator__generic, 'flow_list_earlier_declarator__file': flow_list_earlier_declarator__file, 'flow_list_earlier_declarator__pkg': flow_list_earlier_declarator__pkg, 'flow_list_earlier_declarator__closure': flow_list_earlier_declarator__closure, 'flow_list_earlier_declarator__iface': flow_list_earlier_declarator__iface, 'flow_list_earlier_declarator__field': flow_list_earlier_declarator__field, 'flow_list_earlier_declarator__elem': flow_list_earlier_declarator__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_list_earlier_declarator_string__call': flow_list_earlier_declarator_string__call, 'flow_list_earlier_declarator_string__generic': flow_list_earlier_declarator_string__generic, 'flow_list_earlier_declarator_string__file': flow_list_earlier_declarator_string__file, 'flow_list_earlier_declarator_string__pkg': flow_list_earlier_declarator_string__pkg, 'flow_list_earlier_declarator_string__closure': flow_list_earlier_declarator_string__closure, 'flow_list_earlier_declarator_string__iface': flow_list_earlier_declarator_string__iface, 'flow_list_earlier_declarator_string__field': flow_list_earlier_declarator_string__field, 'flow_list_earlier_declarator_string__elem': flow_list_earlier_declarator_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_list_earlier_declarator__mixin': flow_list_earlier_declarator__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_list_earlier_declarator_string__mixin': flow_list_earlier_declarator_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
