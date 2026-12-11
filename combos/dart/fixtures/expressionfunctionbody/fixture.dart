import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__call(int v) => v; // @p 47-48 fixture.dart:13:5 giveflow_arrow_body_result__call

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__call(a);
  sink(r);
}

void flow_arrow_body_result__call() {
  p('fixture.dart:23:6 flow_arrow_body_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int giveflow_arrow_body_result__generic(int v) => v; // @p 50-51 fixture.dart:29:5 giveflow_arrow_body_result__generic

void flow_arrow_body_result__generic() {
  p('fixture.dart:31:6 flow_arrow_body_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__generic(a);
  sink(r);
}

int giveflow_arrow_body_result__file(int v) => v; // @p 47-48 fixture.dart:46:5 giveflow_arrow_body_result__file

void flow_arrow_body_result__file() {
  p('fixture.dart:48:6 flow_arrow_body_result__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_arrow_body_result__pkg() {
  p('fixture.dart:54:6 flow_arrow_body_result__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int giveflow_arrow_body_result__closure(int v) => v; // @p 50-51 fixture.dart:60:5 giveflow_arrow_body_result__closure

void flow_arrow_body_result__closure() {
  p('fixture.dart:62:6 flow_arrow_body_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__closure(a);
    sink(r);
  };
  ctxCl();
}

int giveflow_arrow_body_result__iface(int v) => v; // @p 48-49 fixture.dart:75:5 giveflow_arrow_body_result__iface

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:82:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__iface(a);
    sink(r);
  }
}

void flow_arrow_body_result__iface() {
  p('fixture.dart:91:6 flow_arrow_body_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int giveflow_arrow_body_result__field(int v) => v; // @p 48-49 fixture.dart:98:5 giveflow_arrow_body_result__field

class CtxBoxE {
  int f = 0;
}

void flow_arrow_body_result__field() {
  p('fixture.dart:104:6 flow_arrow_body_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__field(a);
  sink(r);
}

int giveflow_arrow_body_result__elem(int v) => v; // @p 47-48 fixture.dart:116:5 giveflow_arrow_body_result__elem

void flow_arrow_body_result__elem() {
  p('fixture.dart:118:6 flow_arrow_body_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__elem(a);
  sink(r);
}

int givectrl_1__call(int v) => v; // @p 31-32 fixture.dart:129:5 givectrl_1__call

void ctxCallC(int ctxSrc) {
  p('fixture.dart:131:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:139:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int givectrl_1__generic(int v) => v; // @p 34-35 fixture.dart:145:5 givectrl_1__generic

void ctrl_1__generic() {
  p('fixture.dart:147:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:153:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__generic(a);
  sink(r);
}

int givectrl_1__file(int v) => v; // @p 31-32 fixture.dart:162:5 givectrl_1__file

void ctrl_1__file() {
  p('fixture.dart:164:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:170:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int givectrl_1__closure(int v) => v; // @p 34-35 fixture.dart:176:5 givectrl_1__closure

void ctrl_1__closure() {
  p('fixture.dart:178:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:181:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int givectrl_1__iface(int v) => v; // @p 32-33 fixture.dart:191:5 givectrl_1__iface

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:198:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:207:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int givectrl_1__field(int v) => v; // @p 32-33 fixture.dart:214:5 givectrl_1__field

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:220:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__field(a);
  sink(r);
}

int givectrl_1__elem(int v) => v; // @p 31-32 fixture.dart:232:5 givectrl_1__elem

void ctrl_1__elem() {
  p('fixture.dart:234:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  sink(r);
}

String giveflow_arrow_body_result_string__call(String v) => v; // @p 60-61 fixture.dart:245:8 giveflow_arrow_body_result_string__call

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:247:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__call(a);
  sinkString(r);
}

void flow_arrow_body_result_string__call() {
  p('fixture.dart:255:6 flow_arrow_body_result_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String giveflow_arrow_body_result_string__generic(String v) => v; // @p 63-64 fixture.dart:261:8 giveflow_arrow_body_result_string__generic

void flow_arrow_body_result_string__generic() {
  p('fixture.dart:263:6 flow_arrow_body_result_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:269:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__generic(a);
  sinkString(r);
}

String giveflow_arrow_body_result_string__file(String v) => v; // @p 60-61 fixture.dart:278:8 giveflow_arrow_body_result_string__file

void flow_arrow_body_result_string__file() {
  p('fixture.dart:280:6 flow_arrow_body_result_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_arrow_body_result_string__pkg() {
  p('fixture.dart:286:6 flow_arrow_body_result_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String giveflow_arrow_body_result_string__closure(String v) => v; // @p 63-64 fixture.dart:292:8 giveflow_arrow_body_result_string__closure

void flow_arrow_body_result_string__closure() {
  p('fixture.dart:294:6 flow_arrow_body_result_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:297:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = giveflow_arrow_body_result_string__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String giveflow_arrow_body_result_string__iface(String v) => v; // @p 61-62 fixture.dart:307:8 giveflow_arrow_body_result_string__iface

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:314:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = giveflow_arrow_body_result_string__iface(a);
    sinkString(r);
  }
}

void flow_arrow_body_result_string__iface() {
  p('fixture.dart:323:6 flow_arrow_body_result_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String giveflow_arrow_body_result_string__field(String v) => v; // @p 61-62 fixture.dart:330:8 giveflow_arrow_body_result_string__field

class CtxBoxSE {
  String f = "";
}

void flow_arrow_body_result_string__field() {
  p('fixture.dart:336:6 flow_arrow_body_result_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__field(a);
  sinkString(r);
}

String giveflow_arrow_body_result_string__elem(String v) => v; // @p 60-61 fixture.dart:348:8 giveflow_arrow_body_result_string__elem

void flow_arrow_body_result_string__elem() {
  p('fixture.dart:350:6 flow_arrow_body_result_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__elem(a);
  sinkString(r);
}

String givectrl_2__call(String v) => v; // @p 37-38 fixture.dart:361:8 givectrl_2__call

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:363:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__call(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:371:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String givectrl_2__generic(String v) => v; // @p 40-41 fixture.dart:377:8 givectrl_2__generic

void ctrl_2__generic() {
  p('fixture.dart:379:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:385:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__generic(a);
  sinkString(r);
}

String givectrl_2__file(String v) => v; // @p 37-38 fixture.dart:394:8 givectrl_2__file

void ctrl_2__file() {
  p('fixture.dart:396:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:402:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String givectrl_2__closure(String v) => v; // @p 40-41 fixture.dart:408:8 givectrl_2__closure

void ctrl_2__closure() {
  p('fixture.dart:410:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:413:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = givectrl_2__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String givectrl_2__iface(String v) => v; // @p 38-39 fixture.dart:423:8 givectrl_2__iface

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:430:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = givectrl_2__iface(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:439:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String givectrl_2__field(String v) => v; // @p 38-39 fixture.dart:446:8 givectrl_2__field

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:452:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__field(a);
  sinkString(r);
}

String givectrl_2__elem(String v) => v; // @p 37-38 fixture.dart:464:8 givectrl_2__elem

void ctrl_2__elem() {
  p('fixture.dart:466:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__elem(a);
  sinkString(r);
}

int giveflow_arrow_body_result__mixin(int v) => v; // @p 48-49 fixture.dart:477:5 giveflow_arrow_body_result__mixin

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:480:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__mixin(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_arrow_body_result__mixin() {
  p('fixture.dart:491:6 flow_arrow_body_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int givectrl_1__mixin(int v) => v; // @p 32-33 fixture.dart:498:5 givectrl_1__mixin

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:501:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__mixin(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:512:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String giveflow_arrow_body_result_string__mixin(String v) => v; // @p 61-62 fixture.dart:519:8 giveflow_arrow_body_result_string__mixin

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:522:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = giveflow_arrow_body_result_string__mixin(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_arrow_body_result_string__mixin() {
  p('fixture.dart:533:6 flow_arrow_body_result_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String givectrl_2__mixin(String v) => v; // @p 38-39 fixture.dart:540:8 givectrl_2__mixin

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:543:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = givectrl_2__mixin(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:554:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__call': flow_arrow_body_result__call, 'flow_arrow_body_result__generic': flow_arrow_body_result__generic, 'flow_arrow_body_result__file': flow_arrow_body_result__file, 'flow_arrow_body_result__pkg': flow_arrow_body_result__pkg, 'flow_arrow_body_result__closure': flow_arrow_body_result__closure, 'flow_arrow_body_result__iface': flow_arrow_body_result__iface, 'flow_arrow_body_result__field': flow_arrow_body_result__field, 'flow_arrow_body_result__elem': flow_arrow_body_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_arrow_body_result_string__call': flow_arrow_body_result_string__call, 'flow_arrow_body_result_string__generic': flow_arrow_body_result_string__generic, 'flow_arrow_body_result_string__file': flow_arrow_body_result_string__file, 'flow_arrow_body_result_string__pkg': flow_arrow_body_result_string__pkg, 'flow_arrow_body_result_string__closure': flow_arrow_body_result_string__closure, 'flow_arrow_body_result_string__iface': flow_arrow_body_result_string__iface, 'flow_arrow_body_result_string__field': flow_arrow_body_result_string__field, 'flow_arrow_body_result_string__elem': flow_arrow_body_result_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_arrow_body_result__mixin': flow_arrow_body_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_arrow_body_result_string__mixin': flow_arrow_body_result_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
