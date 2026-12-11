import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__call {
  final int n;
  Shapeflow_factory_arg_field__call._(this.n);

  factory Shapeflow_factory_arg_field__call(int n) {
    p('fixture.dart:17:11 Shapeflow_factory_arg_field__call');
    return Shapeflow_factory_arg_field__call._(n);
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__call(a).n;
  sink(r);
}

void flow_factory_arg_field__call() {
  p('fixture.dart:31:6 flow_factory_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Shapeflow_factory_arg_field__generic {
  final int n;
  Shapeflow_factory_arg_field__generic._(this.n);

  factory Shapeflow_factory_arg_field__generic(int n) {
    p('fixture.dart:41:11 Shapeflow_factory_arg_field__generic');
    return Shapeflow_factory_arg_field__generic._(n);
  }
}

void flow_factory_arg_field__generic() {
  p('fixture.dart:47:6 flow_factory_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__generic(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field__file {
  final int n;
  Shapeflow_factory_arg_field__file._(this.n);

  factory Shapeflow_factory_arg_field__file(int n) {
    p('fixture.dart:66:11 Shapeflow_factory_arg_field__file');
    return Shapeflow_factory_arg_field__file._(n);
  }
}

void flow_factory_arg_field__file() {
  p('fixture.dart:72:6 flow_factory_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_factory_arg_field__pkg() {
  p('fixture.dart:78:6 flow_factory_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Shapeflow_factory_arg_field__closure {
  final int n;
  Shapeflow_factory_arg_field__closure._(this.n);

  factory Shapeflow_factory_arg_field__closure(int n) {
    p('fixture.dart:88:11 Shapeflow_factory_arg_field__closure');
    return Shapeflow_factory_arg_field__closure._(n);
  }
}

void flow_factory_arg_field__closure() {
  p('fixture.dart:94:6 flow_factory_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Shapeflow_factory_arg_field__iface {
  final int n;
  Shapeflow_factory_arg_field__iface._(this.n);

  factory Shapeflow_factory_arg_field__iface(int n) {
    p('fixture.dart:111:11 Shapeflow_factory_arg_field__iface');
    return Shapeflow_factory_arg_field__iface._(n);
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:122:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__iface(a).n;
    sink(r);
  }
}

void flow_factory_arg_field__iface() {
  p('fixture.dart:131:6 flow_factory_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Shapeflow_factory_arg_field__field {
  final int n;
  Shapeflow_factory_arg_field__field._(this.n);

  factory Shapeflow_factory_arg_field__field(int n) {
    p('fixture.dart:142:11 Shapeflow_factory_arg_field__field');
    return Shapeflow_factory_arg_field__field._(n);
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_factory_arg_field__field() {
  p('fixture.dart:152:6 flow_factory_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__field(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field__elem {
  final int n;
  Shapeflow_factory_arg_field__elem._(this.n);

  factory Shapeflow_factory_arg_field__elem(int n) {
    p('fixture.dart:168:11 Shapeflow_factory_arg_field__elem');
    return Shapeflow_factory_arg_field__elem._(n);
  }
}

void flow_factory_arg_field__elem() {
  p('fixture.dart:174:6 flow_factory_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__elem(a).n;
  sink(r);
}

class Shapectrl_1__call {
  final int n;
  Shapectrl_1__call._(this.n);

  factory Shapectrl_1__call(int n) {
    p('fixture.dart:189:11 Shapectrl_1__call');
    return Shapectrl_1__call._(n);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:195:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__call(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Shapectrl_1__generic {
  final int n;
  Shapectrl_1__generic._(this.n);

  factory Shapectrl_1__generic(int n) {
    p('fixture.dart:213:11 Shapectrl_1__generic');
    return Shapectrl_1__generic._(n);
  }
}

void ctrl_1__generic() {
  p('fixture.dart:219:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__generic(a).n;
  sink(r);
}

class Shapectrl_1__file {
  final int n;
  Shapectrl_1__file._(this.n);

  factory Shapectrl_1__file(int n) {
    p('fixture.dart:238:11 Shapectrl_1__file');
    return Shapectrl_1__file._(n);
  }
}

void ctrl_1__file() {
  p('fixture.dart:244:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:250:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Shapectrl_1__closure {
  final int n;
  Shapectrl_1__closure._(this.n);

  factory Shapectrl_1__closure(int n) {
    p('fixture.dart:260:11 Shapectrl_1__closure');
    return Shapectrl_1__closure._(n);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:266:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:269:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Shapectrl_1__iface {
  final int n;
  Shapectrl_1__iface._(this.n);

  factory Shapectrl_1__iface(int n) {
    p('fixture.dart:283:11 Shapectrl_1__iface');
    return Shapectrl_1__iface._(n);
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__iface(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Shapectrl_1__field {
  final int n;
  Shapectrl_1__field._(this.n);

  factory Shapectrl_1__field(int n) {
    p('fixture.dart:314:11 Shapectrl_1__field');
    return Shapectrl_1__field._(n);
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:324:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__field(a).n;
  sink(r);
}

class Shapectrl_1__elem {
  final int n;
  Shapectrl_1__elem._(this.n);

  factory Shapectrl_1__elem(int n) {
    p('fixture.dart:340:11 Shapectrl_1__elem');
    return Shapectrl_1__elem._(n);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:346:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__elem(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field_string__call {
  final String n;
  Shapeflow_factory_arg_field_string__call._(this.n);

  factory Shapeflow_factory_arg_field_string__call(String n) {
    p('fixture.dart:361:11 Shapeflow_factory_arg_field_string__call');
    return Shapeflow_factory_arg_field_string__call._(n);
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:367:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__call(a).n;
  sinkString(r);
}

void flow_factory_arg_field_string__call() {
  p('fixture.dart:375:6 flow_factory_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Shapeflow_factory_arg_field_string__generic {
  final String n;
  Shapeflow_factory_arg_field_string__generic._(this.n);

  factory Shapeflow_factory_arg_field_string__generic(String n) {
    p('fixture.dart:385:11 Shapeflow_factory_arg_field_string__generic');
    return Shapeflow_factory_arg_field_string__generic._(n);
  }
}

void flow_factory_arg_field_string__generic() {
  p('fixture.dart:391:6 flow_factory_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:397:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__generic(a).n;
  sinkString(r);
}

class Shapeflow_factory_arg_field_string__file {
  final String n;
  Shapeflow_factory_arg_field_string__file._(this.n);

  factory Shapeflow_factory_arg_field_string__file(String n) {
    p('fixture.dart:410:11 Shapeflow_factory_arg_field_string__file');
    return Shapeflow_factory_arg_field_string__file._(n);
  }
}

void flow_factory_arg_field_string__file() {
  p('fixture.dart:416:6 flow_factory_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_factory_arg_field_string__pkg() {
  p('fixture.dart:422:6 flow_factory_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Shapeflow_factory_arg_field_string__closure {
  final String n;
  Shapeflow_factory_arg_field_string__closure._(this.n);

  factory Shapeflow_factory_arg_field_string__closure(String n) {
    p('fixture.dart:432:11 Shapeflow_factory_arg_field_string__closure');
    return Shapeflow_factory_arg_field_string__closure._(n);
  }
}

void flow_factory_arg_field_string__closure() {
  p('fixture.dart:438:6 flow_factory_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:441:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Shapeflow_factory_arg_field_string__closure(a).n;
    sinkString(r);
  };
  ctxCl();
}

class Shapeflow_factory_arg_field_string__iface {
  final String n;
  Shapeflow_factory_arg_field_string__iface._(this.n);

  factory Shapeflow_factory_arg_field_string__iface(String n) {
    p('fixture.dart:455:11 Shapeflow_factory_arg_field_string__iface');
    return Shapeflow_factory_arg_field_string__iface._(n);
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:466:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Shapeflow_factory_arg_field_string__iface(a).n;
    sinkString(r);
  }
}

void flow_factory_arg_field_string__iface() {
  p('fixture.dart:475:6 flow_factory_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Shapeflow_factory_arg_field_string__field {
  final String n;
  Shapeflow_factory_arg_field_string__field._(this.n);

  factory Shapeflow_factory_arg_field_string__field(String n) {
    p('fixture.dart:486:11 Shapeflow_factory_arg_field_string__field');
    return Shapeflow_factory_arg_field_string__field._(n);
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_factory_arg_field_string__field() {
  p('fixture.dart:496:6 flow_factory_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__field(a).n;
  sinkString(r);
}

class Shapeflow_factory_arg_field_string__elem {
  final String n;
  Shapeflow_factory_arg_field_string__elem._(this.n);

  factory Shapeflow_factory_arg_field_string__elem(String n) {
    p('fixture.dart:512:11 Shapeflow_factory_arg_field_string__elem');
    return Shapeflow_factory_arg_field_string__elem._(n);
  }
}

void flow_factory_arg_field_string__elem() {
  p('fixture.dart:518:6 flow_factory_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__elem(a).n;
  sinkString(r);
}

class Shapectrl_2__call {
  final String n;
  Shapectrl_2__call._(this.n);

  factory Shapectrl_2__call(String n) {
    p('fixture.dart:533:11 Shapectrl_2__call');
    return Shapectrl_2__call._(n);
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:539:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__call(a).n;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:547:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Shapectrl_2__generic {
  final String n;
  Shapectrl_2__generic._(this.n);

  factory Shapectrl_2__generic(String n) {
    p('fixture.dart:557:11 Shapectrl_2__generic');
    return Shapectrl_2__generic._(n);
  }
}

void ctrl_2__generic() {
  p('fixture.dart:563:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:569:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__generic(a).n;
  sinkString(r);
}

class Shapectrl_2__file {
  final String n;
  Shapectrl_2__file._(this.n);

  factory Shapectrl_2__file(String n) {
    p('fixture.dart:582:11 Shapectrl_2__file');
    return Shapectrl_2__file._(n);
  }
}

void ctrl_2__file() {
  p('fixture.dart:588:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:594:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Shapectrl_2__closure {
  final String n;
  Shapectrl_2__closure._(this.n);

  factory Shapectrl_2__closure(String n) {
    p('fixture.dart:604:11 Shapectrl_2__closure');
    return Shapectrl_2__closure._(n);
  }
}

void ctrl_2__closure() {
  p('fixture.dart:610:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:613:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Shapectrl_2__closure(a).n;
    sinkString(r);
  };
  ctxCl();
}

class Shapectrl_2__iface {
  final String n;
  Shapectrl_2__iface._(this.n);

  factory Shapectrl_2__iface(String n) {
    p('fixture.dart:627:11 Shapectrl_2__iface');
    return Shapectrl_2__iface._(n);
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:638:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Shapectrl_2__iface(a).n;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:647:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Shapectrl_2__field {
  final String n;
  Shapectrl_2__field._(this.n);

  factory Shapectrl_2__field(String n) {
    p('fixture.dart:658:11 Shapectrl_2__field');
    return Shapectrl_2__field._(n);
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:668:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__field(a).n;
  sinkString(r);
}

class Shapectrl_2__elem {
  final String n;
  Shapectrl_2__elem._(this.n);

  factory Shapectrl_2__elem(String n) {
    p('fixture.dart:684:11 Shapectrl_2__elem');
    return Shapectrl_2__elem._(n);
  }
}

void ctrl_2__elem() {
  p('fixture.dart:690:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__elem(a).n;
  sinkString(r);
}

class Shapeflow_factory_arg_field__mixin {
  final int n;
  Shapeflow_factory_arg_field__mixin._(this.n);

  factory Shapeflow_factory_arg_field__mixin(int n) {
    p('fixture.dart:705:11 Shapeflow_factory_arg_field__mixin');
    return Shapeflow_factory_arg_field__mixin._(n);
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:712:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__mixin(a).n;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_factory_arg_field__mixin() {
  p('fixture.dart:723:6 flow_factory_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Shapectrl_1__mixin {
  final int n;
  Shapectrl_1__mixin._(this.n);

  factory Shapectrl_1__mixin(int n) {
    p('fixture.dart:734:11 Shapectrl_1__mixin');
    return Shapectrl_1__mixin._(n);
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:741:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__mixin(a).n;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:752:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Shapeflow_factory_arg_field_string__mixin {
  final String n;
  Shapeflow_factory_arg_field_string__mixin._(this.n);

  factory Shapeflow_factory_arg_field_string__mixin(String n) {
    p('fixture.dart:763:11 Shapeflow_factory_arg_field_string__mixin');
    return Shapeflow_factory_arg_field_string__mixin._(n);
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:770:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Shapeflow_factory_arg_field_string__mixin(a).n;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_factory_arg_field_string__mixin() {
  p('fixture.dart:781:6 flow_factory_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Shapectrl_2__mixin {
  final String n;
  Shapectrl_2__mixin._(this.n);

  factory Shapectrl_2__mixin(String n) {
    p('fixture.dart:792:11 Shapectrl_2__mixin');
    return Shapectrl_2__mixin._(n);
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:799:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Shapectrl_2__mixin(a).n;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:810:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__call': flow_factory_arg_field__call, 'flow_factory_arg_field__generic': flow_factory_arg_field__generic, 'flow_factory_arg_field__file': flow_factory_arg_field__file, 'flow_factory_arg_field__pkg': flow_factory_arg_field__pkg, 'flow_factory_arg_field__closure': flow_factory_arg_field__closure, 'flow_factory_arg_field__iface': flow_factory_arg_field__iface, 'flow_factory_arg_field__field': flow_factory_arg_field__field, 'flow_factory_arg_field__elem': flow_factory_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_factory_arg_field_string__call': flow_factory_arg_field_string__call, 'flow_factory_arg_field_string__generic': flow_factory_arg_field_string__generic, 'flow_factory_arg_field_string__file': flow_factory_arg_field_string__file, 'flow_factory_arg_field_string__pkg': flow_factory_arg_field_string__pkg, 'flow_factory_arg_field_string__closure': flow_factory_arg_field_string__closure, 'flow_factory_arg_field_string__iface': flow_factory_arg_field_string__iface, 'flow_factory_arg_field_string__field': flow_factory_arg_field_string__field, 'flow_factory_arg_field_string__elem': flow_factory_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_factory_arg_field__mixin': flow_factory_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_factory_arg_field_string__mixin': flow_factory_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
