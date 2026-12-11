import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__call {
  int s = 0;
  int take() {
    p('fixture.dart:15:7 Upflow_extends_inherited_field__call.take');
    return s;
  }
}
class Downflow_extends_inherited_field__call extends Upflow_extends_inherited_field__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void flow_extends_inherited_field__call() {
  p('fixture.dart:32:6 flow_extends_inherited_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Upflow_extends_inherited_field__generic {
  int s = 0;
  int take() {
    p('fixture.dart:40:7 Upflow_extends_inherited_field__generic.take');
    return s;
  }
}
class Downflow_extends_inherited_field__generic extends Upflow_extends_inherited_field__generic {}

void flow_extends_inherited_field__generic() {
  p('fixture.dart:47:6 flow_extends_inherited_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field__file {
  int s = 0;
  int take() {
    p('fixture.dart:66:7 Upflow_extends_inherited_field__file.take');
    return s;
  }
}
class Downflow_extends_inherited_field__file extends Upflow_extends_inherited_field__file {}

void flow_extends_inherited_field__file() {
  p('fixture.dart:73:6 flow_extends_inherited_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extends_inherited_field__pkg() {
  p('fixture.dart:79:6 flow_extends_inherited_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Upflow_extends_inherited_field__closure {
  int s = 0;
  int take() {
    p('fixture.dart:87:7 Upflow_extends_inherited_field__closure.take');
    return s;
  }
}
class Downflow_extends_inherited_field__closure extends Upflow_extends_inherited_field__closure {}

void flow_extends_inherited_field__closure() {
  p('fixture.dart:94:6 flow_extends_inherited_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Upflow_extends_inherited_field__iface {
  int s = 0;
  int take() {
    p('fixture.dart:111:7 Upflow_extends_inherited_field__iface.take');
    return s;
  }
}
class Downflow_extends_inherited_field__iface extends Upflow_extends_inherited_field__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:123:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void flow_extends_inherited_field__iface() {
  p('fixture.dart:134:6 flow_extends_inherited_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Upflow_extends_inherited_field__field {
  int s = 0;
  int take() {
    p('fixture.dart:143:7 Upflow_extends_inherited_field__field.take');
    return s;
  }
}
class Downflow_extends_inherited_field__field extends Upflow_extends_inherited_field__field {}

class CtxBoxE {
  int f = 0;
}

void flow_extends_inherited_field__field() {
  p('fixture.dart:154:6 flow_extends_inherited_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field__elem {
  int s = 0;
  int take() {
    p('fixture.dart:170:7 Upflow_extends_inherited_field__elem.take');
    return s;
  }
}
class Downflow_extends_inherited_field__elem extends Upflow_extends_inherited_field__elem {}

void flow_extends_inherited_field__elem() {
  p('fixture.dart:177:6 flow_extends_inherited_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:192:7 Upctrl_1__call.take');
    return s;
  }
}
class Downctrl_1__call extends Upctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:199:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:209:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Upctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:217:7 Upctrl_1__generic.take');
    return s;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:224:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:230:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__file {
  int s = 0;
  int take() {
    p('fixture.dart:243:7 Upctrl_1__file.take');
    return s;
  }
}
class Downctrl_1__file extends Upctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:250:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:256:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Upctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:264:7 Upctrl_1__closure.take');
    return s;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:271:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:274:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Upctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:288:7 Upctrl_1__iface.take');
    return s;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:300:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:311:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Upctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:320:7 Upctrl_1__field.take');
    return s;
  }
}
class Downctrl_1__field extends Upctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:331:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:347:7 Upctrl_1__elem.take');
    return s;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:354:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field_string__call {
  String s = "";
  String take() {
    p('fixture.dart:369:10 Upflow_extends_inherited_field_string__call.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__call extends Upflow_extends_inherited_field_string__call {}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:376:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__call();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

void flow_extends_inherited_field_string__call() {
  p('fixture.dart:386:6 flow_extends_inherited_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Upflow_extends_inherited_field_string__generic {
  String s = "";
  String take() {
    p('fixture.dart:394:10 Upflow_extends_inherited_field_string__generic.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__generic extends Upflow_extends_inherited_field_string__generic {}

void flow_extends_inherited_field_string__generic() {
  p('fixture.dart:401:6 flow_extends_inherited_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:407:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__generic();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upflow_extends_inherited_field_string__file {
  String s = "";
  String take() {
    p('fixture.dart:420:10 Upflow_extends_inherited_field_string__file.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__file extends Upflow_extends_inherited_field_string__file {}

void flow_extends_inherited_field_string__file() {
  p('fixture.dart:427:6 flow_extends_inherited_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_extends_inherited_field_string__pkg() {
  p('fixture.dart:433:6 flow_extends_inherited_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Upflow_extends_inherited_field_string__closure {
  String s = "";
  String take() {
    p('fixture.dart:441:10 Upflow_extends_inherited_field_string__closure.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__closure extends Upflow_extends_inherited_field_string__closure {}

void flow_extends_inherited_field_string__closure() {
  p('fixture.dart:448:6 flow_extends_inherited_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:451:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_extends_inherited_field_string__closure();
    o.s = a;
    final r = o.take();
    sinkString(r);
  };
  ctxCl();
}

class Upflow_extends_inherited_field_string__iface {
  String s = "";
  String take() {
    p('fixture.dart:465:10 Upflow_extends_inherited_field_string__iface.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__iface extends Upflow_extends_inherited_field_string__iface {}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:477:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_extends_inherited_field_string__iface();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

void flow_extends_inherited_field_string__iface() {
  p('fixture.dart:488:6 flow_extends_inherited_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Upflow_extends_inherited_field_string__field {
  String s = "";
  String take() {
    p('fixture.dart:497:10 Upflow_extends_inherited_field_string__field.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__field extends Upflow_extends_inherited_field_string__field {}

class CtxBoxSE {
  String f = "";
}

void flow_extends_inherited_field_string__field() {
  p('fixture.dart:508:6 flow_extends_inherited_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__field();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upflow_extends_inherited_field_string__elem {
  String s = "";
  String take() {
    p('fixture.dart:524:10 Upflow_extends_inherited_field_string__elem.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__elem extends Upflow_extends_inherited_field_string__elem {}

void flow_extends_inherited_field_string__elem() {
  p('fixture.dart:531:6 flow_extends_inherited_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__elem();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upctrl_2__call {
  String s = "";
  String take() {
    p('fixture.dart:546:10 Upctrl_2__call.take');
    return s;
  }
}
class Downctrl_2__call extends Upctrl_2__call {}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:553:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__call();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:563:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Upctrl_2__generic {
  String s = "";
  String take() {
    p('fixture.dart:571:10 Upctrl_2__generic.take');
    return s;
  }
}
class Downctrl_2__generic extends Upctrl_2__generic {}

void ctrl_2__generic() {
  p('fixture.dart:578:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:584:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__generic();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upctrl_2__file {
  String s = "";
  String take() {
    p('fixture.dart:597:10 Upctrl_2__file.take');
    return s;
  }
}
class Downctrl_2__file extends Upctrl_2__file {}

void ctrl_2__file() {
  p('fixture.dart:604:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:610:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Upctrl_2__closure {
  String s = "";
  String take() {
    p('fixture.dart:618:10 Upctrl_2__closure.take');
    return s;
  }
}
class Downctrl_2__closure extends Upctrl_2__closure {}

void ctrl_2__closure() {
  p('fixture.dart:625:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:628:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__closure();
    o.s = a;
    final r = o.take();
    sinkString(r);
  };
  ctxCl();
}

class Upctrl_2__iface {
  String s = "";
  String take() {
    p('fixture.dart:642:10 Upctrl_2__iface.take');
    return s;
  }
}
class Downctrl_2__iface extends Upctrl_2__iface {}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:654:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__iface();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:665:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Upctrl_2__field {
  String s = "";
  String take() {
    p('fixture.dart:674:10 Upctrl_2__field.take');
    return s;
  }
}
class Downctrl_2__field extends Upctrl_2__field {}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:685:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__field();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upctrl_2__elem {
  String s = "";
  String take() {
    p('fixture.dart:701:10 Upctrl_2__elem.take');
    return s;
  }
}
class Downctrl_2__elem extends Upctrl_2__elem {}

void ctrl_2__elem() {
  p('fixture.dart:708:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__elem();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upflow_extends_inherited_field__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:723:7 Upflow_extends_inherited_field__mixin.take');
    return s;
  }
}
class Downflow_extends_inherited_field__mixin extends Upflow_extends_inherited_field__mixin {}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:731:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__mixin();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_extends_inherited_field__mixin() {
  p('fixture.dart:744:6 flow_extends_inherited_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Upctrl_1__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:753:7 Upctrl_1__mixin.take');
    return s;
  }
}
class Downctrl_1__mixin extends Upctrl_1__mixin {}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:761:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__mixin();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:774:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Upflow_extends_inherited_field_string__mixin {
  String s = "";
  String take() {
    p('fixture.dart:783:10 Upflow_extends_inherited_field_string__mixin.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__mixin extends Upflow_extends_inherited_field_string__mixin {}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:791:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_extends_inherited_field_string__mixin();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_extends_inherited_field_string__mixin() {
  p('fixture.dart:804:6 flow_extends_inherited_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Upctrl_2__mixin {
  String s = "";
  String take() {
    p('fixture.dart:813:10 Upctrl_2__mixin.take');
    return s;
  }
}
class Downctrl_2__mixin extends Upctrl_2__mixin {}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:821:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__mixin();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:834:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__call': flow_extends_inherited_field__call, 'flow_extends_inherited_field__generic': flow_extends_inherited_field__generic, 'flow_extends_inherited_field__file': flow_extends_inherited_field__file, 'flow_extends_inherited_field__pkg': flow_extends_inherited_field__pkg, 'flow_extends_inherited_field__closure': flow_extends_inherited_field__closure, 'flow_extends_inherited_field__iface': flow_extends_inherited_field__iface, 'flow_extends_inherited_field__field': flow_extends_inherited_field__field, 'flow_extends_inherited_field__elem': flow_extends_inherited_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extends_inherited_field_string__call': flow_extends_inherited_field_string__call, 'flow_extends_inherited_field_string__generic': flow_extends_inherited_field_string__generic, 'flow_extends_inherited_field_string__file': flow_extends_inherited_field_string__file, 'flow_extends_inherited_field_string__pkg': flow_extends_inherited_field_string__pkg, 'flow_extends_inherited_field_string__closure': flow_extends_inherited_field_string__closure, 'flow_extends_inherited_field_string__iface': flow_extends_inherited_field_string__iface, 'flow_extends_inherited_field_string__field': flow_extends_inherited_field_string__field, 'flow_extends_inherited_field_string__elem': flow_extends_inherited_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_extends_inherited_field__mixin': flow_extends_inherited_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_extends_inherited_field_string__mixin': flow_extends_inherited_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
