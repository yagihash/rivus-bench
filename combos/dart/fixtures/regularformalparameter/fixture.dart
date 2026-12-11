import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param__call(x) {
  p('fixture.dart:13:5 twiceflow_regular_arg_param__call');
  return x + x;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__call(a);
  sink(r);
}

void flow_regular_arg_param__call() {
  p('fixture.dart:26:6 flow_regular_arg_param__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int twiceflow_regular_arg_param__generic(x) {
  p('fixture.dart:32:5 twiceflow_regular_arg_param__generic');
  return x + x;
}

void flow_regular_arg_param__generic() {
  p('fixture.dart:37:6 flow_regular_arg_param__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__generic(a);
  sink(r);
}

int twiceflow_regular_arg_param__file(x) {
  p('fixture.dart:52:5 twiceflow_regular_arg_param__file');
  return x + x;
}

void flow_regular_arg_param__file() {
  p('fixture.dart:57:6 flow_regular_arg_param__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_regular_arg_param__pkg() {
  p('fixture.dart:63:6 flow_regular_arg_param__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int twiceflow_regular_arg_param__closure(x) {
  p('fixture.dart:69:5 twiceflow_regular_arg_param__closure');
  return x + x;
}

void flow_regular_arg_param__closure() {
  p('fixture.dart:74:6 flow_regular_arg_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__closure(a);
    sink(r);
  };
  ctxCl();
}

int twiceflow_regular_arg_param__iface(x) {
  p('fixture.dart:87:5 twiceflow_regular_arg_param__iface');
  return x + x;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__iface(a);
    sink(r);
  }
}

void flow_regular_arg_param__iface() {
  p('fixture.dart:106:6 flow_regular_arg_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int twiceflow_regular_arg_param__field(x) {
  p('fixture.dart:113:5 twiceflow_regular_arg_param__field');
  return x + x;
}

class CtxBoxE {
  int f = 0;
}

void flow_regular_arg_param__field() {
  p('fixture.dart:122:6 flow_regular_arg_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__field(a);
  sink(r);
}

int twiceflow_regular_arg_param__elem(x) {
  p('fixture.dart:134:5 twiceflow_regular_arg_param__elem');
  return x + x;
}

void flow_regular_arg_param__elem() {
  p('fixture.dart:139:6 flow_regular_arg_param__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__elem(a);
  sink(r);
}

int twicectrl_1__call(x) {
  p('fixture.dart:150:5 twicectrl_1__call');
  return x + x;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int twicectrl_1__generic(x) {
  p('fixture.dart:169:5 twicectrl_1__generic');
  return x + x;
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:180:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__generic(a);
  sink(r);
}

int twicectrl_1__file(x) {
  p('fixture.dart:189:5 twicectrl_1__file');
  return x + x;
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

int twicectrl_1__closure(x) {
  p('fixture.dart:206:5 twicectrl_1__closure');
  return x + x;
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int twicectrl_1__iface(x) {
  p('fixture.dart:224:5 twicectrl_1__iface');
  return x + x;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int twicectrl_1__field(x) {
  p('fixture.dart:250:5 twicectrl_1__field');
  return x + x;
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
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__field(a);
  sink(r);
}

int twicectrl_1__elem(x) {
  p('fixture.dart:271:5 twicectrl_1__elem');
  return x + x;
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__elem(a);
  sink(r);
}

String twiceflow_regular_arg_param_string__call(x) {
  p('fixture.dart:287:8 twiceflow_regular_arg_param_string__call');
  return x + x;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:292:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__call(a);
  sinkString(r);
}

void flow_regular_arg_param_string__call() {
  p('fixture.dart:300:6 flow_regular_arg_param_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String twiceflow_regular_arg_param_string__generic(x) {
  p('fixture.dart:306:8 twiceflow_regular_arg_param_string__generic');
  return x + x;
}

void flow_regular_arg_param_string__generic() {
  p('fixture.dart:311:6 flow_regular_arg_param_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:317:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__generic(a);
  sinkString(r);
}

String twiceflow_regular_arg_param_string__file(x) {
  p('fixture.dart:326:8 twiceflow_regular_arg_param_string__file');
  return x + x;
}

void flow_regular_arg_param_string__file() {
  p('fixture.dart:331:6 flow_regular_arg_param_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_regular_arg_param_string__pkg() {
  p('fixture.dart:337:6 flow_regular_arg_param_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String twiceflow_regular_arg_param_string__closure(x) {
  p('fixture.dart:343:8 twiceflow_regular_arg_param_string__closure');
  return x + x;
}

void flow_regular_arg_param_string__closure() {
  p('fixture.dart:348:6 flow_regular_arg_param_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:351:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = twiceflow_regular_arg_param_string__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String twiceflow_regular_arg_param_string__iface(x) {
  p('fixture.dart:361:8 twiceflow_regular_arg_param_string__iface');
  return x + x;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:371:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = twiceflow_regular_arg_param_string__iface(a);
    sinkString(r);
  }
}

void flow_regular_arg_param_string__iface() {
  p('fixture.dart:380:6 flow_regular_arg_param_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String twiceflow_regular_arg_param_string__field(x) {
  p('fixture.dart:387:8 twiceflow_regular_arg_param_string__field');
  return x + x;
}

class CtxBoxSE {
  String f = "";
}

void flow_regular_arg_param_string__field() {
  p('fixture.dart:396:6 flow_regular_arg_param_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__field(a);
  sinkString(r);
}

String twiceflow_regular_arg_param_string__elem(x) {
  p('fixture.dart:408:8 twiceflow_regular_arg_param_string__elem');
  return x + x;
}

void flow_regular_arg_param_string__elem() {
  p('fixture.dart:413:6 flow_regular_arg_param_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__elem(a);
  sinkString(r);
}

String twicectrl_2__call(x) {
  p('fixture.dart:424:8 twicectrl_2__call');
  return x + x;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:429:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__call(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:437:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String twicectrl_2__generic(x) {
  p('fixture.dart:443:8 twicectrl_2__generic');
  return x + x;
}

void ctrl_2__generic() {
  p('fixture.dart:448:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:454:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__generic(a);
  sinkString(r);
}

String twicectrl_2__file(x) {
  p('fixture.dart:463:8 twicectrl_2__file');
  return x + x;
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

String twicectrl_2__closure(x) {
  p('fixture.dart:480:8 twicectrl_2__closure');
  return x + x;
}

void ctrl_2__closure() {
  p('fixture.dart:485:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:488:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__closure(a);
    sinkString(r);
  };
  ctxCl();
}

String twicectrl_2__iface(x) {
  p('fixture.dart:498:8 twicectrl_2__iface');
  return x + x;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:508:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__iface(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:517:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String twicectrl_2__field(x) {
  p('fixture.dart:524:8 twicectrl_2__field');
  return x + x;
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
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__field(a);
  sinkString(r);
}

String twicectrl_2__elem(x) {
  p('fixture.dart:545:8 twicectrl_2__elem');
  return x + x;
}

void ctrl_2__elem() {
  p('fixture.dart:550:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__elem(a);
  sinkString(r);
}

int twiceflow_regular_arg_param__mixin(x) {
  p('fixture.dart:561:5 twiceflow_regular_arg_param__mixin');
  return x + x;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:567:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__mixin(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_regular_arg_param__mixin() {
  p('fixture.dart:578:6 flow_regular_arg_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int twicectrl_1__mixin(x) {
  p('fixture.dart:585:5 twicectrl_1__mixin');
  return x + x;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__mixin(a);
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

String twiceflow_regular_arg_param_string__mixin(x) {
  p('fixture.dart:609:8 twiceflow_regular_arg_param_string__mixin');
  return x + x;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:615:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = twiceflow_regular_arg_param_string__mixin(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_regular_arg_param_string__mixin() {
  p('fixture.dart:626:6 flow_regular_arg_param_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String twicectrl_2__mixin(x) {
  p('fixture.dart:633:8 twicectrl_2__mixin');
  return x + x;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:639:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__mixin(a);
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

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__call': flow_regular_arg_param__call, 'flow_regular_arg_param__generic': flow_regular_arg_param__generic, 'flow_regular_arg_param__file': flow_regular_arg_param__file, 'flow_regular_arg_param__pkg': flow_regular_arg_param__pkg, 'flow_regular_arg_param__closure': flow_regular_arg_param__closure, 'flow_regular_arg_param__iface': flow_regular_arg_param__iface, 'flow_regular_arg_param__field': flow_regular_arg_param__field, 'flow_regular_arg_param__elem': flow_regular_arg_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_regular_arg_param_string__call': flow_regular_arg_param_string__call, 'flow_regular_arg_param_string__generic': flow_regular_arg_param_string__generic, 'flow_regular_arg_param_string__file': flow_regular_arg_param_string__file, 'flow_regular_arg_param_string__pkg': flow_regular_arg_param_string__pkg, 'flow_regular_arg_param_string__closure': flow_regular_arg_param_string__closure, 'flow_regular_arg_param_string__iface': flow_regular_arg_param_string__iface, 'flow_regular_arg_param_string__field': flow_regular_arg_param_string__field, 'flow_regular_arg_param_string__elem': flow_regular_arg_param_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_regular_arg_param__mixin': flow_regular_arg_param__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_regular_arg_param_string__mixin': flow_regular_arg_param_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
