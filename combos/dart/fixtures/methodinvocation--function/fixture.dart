import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__call(int a) {
  p('fixture.dart:13:5 idfnflow_fn_arg_result__call');
  return a;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__call(a);
  sink(r);
}

void flow_fn_arg_result__call() {
  p('fixture.dart:26:6 flow_fn_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int idfnflow_fn_arg_result__generic(int a) {
  p('fixture.dart:32:5 idfnflow_fn_arg_result__generic');
  return a;
}

void flow_fn_arg_result__generic() {
  p('fixture.dart:37:6 flow_fn_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__generic(a);
  sink(r);
}

int idfnflow_fn_arg_result__file(int a) {
  p('fixture.dart:52:5 idfnflow_fn_arg_result__file');
  return a;
}

void flow_fn_arg_result__file() {
  p('fixture.dart:57:6 flow_fn_arg_result__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_fn_arg_result__pkg() {
  p('fixture.dart:63:6 flow_fn_arg_result__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int idfnflow_fn_arg_result__closure(int a) {
  p('fixture.dart:69:5 idfnflow_fn_arg_result__closure');
  return a;
}

void flow_fn_arg_result__closure() {
  p('fixture.dart:74:6 flow_fn_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__closure(a);
    sink(r);
  };
  ctxCl();
}

int idfnflow_fn_arg_result__iface(int a) {
  p('fixture.dart:87:5 idfnflow_fn_arg_result__iface');
  return a;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__iface(a);
    sink(r);
  }
}

void flow_fn_arg_result__iface() {
  p('fixture.dart:106:6 flow_fn_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int idfnflow_fn_arg_result__field(int a) {
  p('fixture.dart:113:5 idfnflow_fn_arg_result__field');
  return a;
}

class CtxBoxE {
  int f = 0;
}

void flow_fn_arg_result__field() {
  p('fixture.dart:122:6 flow_fn_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__field(a);
  sink(r);
}

int idfnflow_fn_arg_result__elem(int a) {
  p('fixture.dart:134:5 idfnflow_fn_arg_result__elem');
  return a;
}

void flow_fn_arg_result__elem() {
  p('fixture.dart:139:6 flow_fn_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__elem(a);
  sink(r);
}

int idfnctrl_1__call(int a) {
  p('fixture.dart:150:5 idfnctrl_1__call');
  return a;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int idfnctrl_1__generic(int a) {
  p('fixture.dart:169:5 idfnctrl_1__generic');
  return a;
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:180:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__generic(a);
  sink(r);
}

int idfnctrl_1__file(int a) {
  p('fixture.dart:189:5 idfnctrl_1__file');
  return a;
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:200:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int idfnctrl_1__closure(int a) {
  p('fixture.dart:206:5 idfnctrl_1__closure');
  return a;
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int idfnctrl_1__iface(int a) {
  p('fixture.dart:224:5 idfnctrl_1__iface');
  return a;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int idfnctrl_1__field(int a) {
  p('fixture.dart:250:5 idfnctrl_1__field');
  return a;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__field(a);
  sink(r);
}

int idfnctrl_1__elem(int a) {
  p('fixture.dart:271:5 idfnctrl_1__elem');
  return a;
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__elem(a);
  sink(r);
}

String idfnflow_fn_arg_result_string__call(String a) {
  p('fixture.dart:287:8 idfnflow_fn_arg_result_string__call');
  return a;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:292:6 ctxCallSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__call(a);
  sinkString(r);
}

void flow_fn_arg_result_string__call() {
  p('fixture.dart:300:6 flow_fn_arg_result_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String idfnflow_fn_arg_result_string__generic(String a) {
  p('fixture.dart:306:8 idfnflow_fn_arg_result_string__generic');
  return a;
}

void flow_fn_arg_result_string__generic() {
  p('fixture.dart:311:6 flow_fn_arg_result_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:317:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__generic(a);
  sinkString(r);
}

String idfnflow_fn_arg_result_string__file(String a) {
  p('fixture.dart:326:8 idfnflow_fn_arg_result_string__file');
  return a;
}

void flow_fn_arg_result_string__file() {
  p('fixture.dart:331:6 flow_fn_arg_result_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_fn_arg_result_string__pkg() {
  p('fixture.dart:337:6 flow_fn_arg_result_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String idfnflow_fn_arg_result_string__closure(String a) {
  p('fixture.dart:343:8 idfnflow_fn_arg_result_string__closure');
  return a;
}

void flow_fn_arg_result_string__closure() {
  p('fixture.dart:348:6 flow_fn_arg_result_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:351:17 func-lit');
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String idfnflow_fn_arg_result_string__iface(String a) {
  p('fixture.dart:361:8 idfnflow_fn_arg_result_string__iface');
  return a;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:371:8 CtxImplSE.run');
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__iface(a);
    sinkString(r);
  }
}

void flow_fn_arg_result_string__iface() {
  p('fixture.dart:380:6 flow_fn_arg_result_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String idfnflow_fn_arg_result_string__field(String a) {
  p('fixture.dart:387:8 idfnflow_fn_arg_result_string__field');
  return a;
}

class CtxBoxSE {
  String f = "";
}

void flow_fn_arg_result_string__field() {
  p('fixture.dart:396:6 flow_fn_arg_result_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__field(a);
  sinkString(r);
}

String idfnflow_fn_arg_result_string__elem(String a) {
  p('fixture.dart:408:8 idfnflow_fn_arg_result_string__elem');
  return a;
}

void flow_fn_arg_result_string__elem() {
  p('fixture.dart:413:6 flow_fn_arg_result_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__elem(a);
  sinkString(r);
}

String idfnctrl_2__call(String a) {
  p('fixture.dart:424:8 idfnctrl_2__call');
  return a;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:429:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__call(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:437:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String idfnctrl_2__generic(String a) {
  p('fixture.dart:443:8 idfnctrl_2__generic');
  return a;
}

void ctrl_2__generic() {
  p('fixture.dart:448:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:454:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__generic(a);
  sinkString(r);
}

String idfnctrl_2__file(String a) {
  p('fixture.dart:463:8 idfnctrl_2__file');
  return a;
}

void ctrl_2__file() {
  p('fixture.dart:468:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:474:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String idfnctrl_2__closure(String a) {
  p('fixture.dart:480:8 idfnctrl_2__closure');
  return a;
}

void ctrl_2__closure() {
  p('fixture.dart:485:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:488:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String idfnctrl_2__iface(String a) {
  p('fixture.dart:498:8 idfnctrl_2__iface');
  return a;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:508:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__iface(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:517:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String idfnctrl_2__field(String a) {
  p('fixture.dart:524:8 idfnctrl_2__field');
  return a;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:533:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__field(a);
  sinkString(r);
}

String idfnctrl_2__elem(String a) {
  p('fixture.dart:545:8 idfnctrl_2__elem');
  return a;
}

void ctrl_2__elem() {
  p('fixture.dart:550:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__elem(a);
  sinkString(r);
}

int idfnflow_fn_arg_result__mixin(int a) {
  p('fixture.dart:561:5 idfnflow_fn_arg_result__mixin');
  return a;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:567:8 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__mixin(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_fn_arg_result__mixin() {
  p('fixture.dart:578:6 flow_fn_arg_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int idfnctrl_1__mixin(int a) {
  p('fixture.dart:585:5 idfnctrl_1__mixin');
  return a;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__mixin(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:602:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String idfnflow_fn_arg_result_string__mixin(String a) {
  p('fixture.dart:609:8 idfnflow_fn_arg_result_string__mixin');
  return a;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:615:8 CtxMixinSE.run');
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__mixin(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_fn_arg_result_string__mixin() {
  p('fixture.dart:626:6 flow_fn_arg_result_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String idfnctrl_2__mixin(String a) {
  p('fixture.dart:633:8 idfnctrl_2__mixin');
  return a;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:639:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__mixin(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:650:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__call': flow_fn_arg_result__call, 'flow_fn_arg_result__generic': flow_fn_arg_result__generic, 'flow_fn_arg_result__file': flow_fn_arg_result__file, 'flow_fn_arg_result__pkg': flow_fn_arg_result__pkg, 'flow_fn_arg_result__closure': flow_fn_arg_result__closure, 'flow_fn_arg_result__iface': flow_fn_arg_result__iface, 'flow_fn_arg_result__field': flow_fn_arg_result__field, 'flow_fn_arg_result__elem': flow_fn_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_fn_arg_result_string__call': flow_fn_arg_result_string__call, 'flow_fn_arg_result_string__generic': flow_fn_arg_result_string__generic, 'flow_fn_arg_result_string__file': flow_fn_arg_result_string__file, 'flow_fn_arg_result_string__pkg': flow_fn_arg_result_string__pkg, 'flow_fn_arg_result_string__closure': flow_fn_arg_result_string__closure, 'flow_fn_arg_result_string__iface': flow_fn_arg_result_string__iface, 'flow_fn_arg_result_string__field': flow_fn_arg_result_string__field, 'flow_fn_arg_result_string__elem': flow_fn_arg_result_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_fn_arg_result__mixin': flow_fn_arg_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_fn_arg_result_string__mixin': flow_fn_arg_result_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
