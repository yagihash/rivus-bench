import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__call {
  int pass(int x) {
    p('fixture.dart:14:7 Passflow_mixin_method_arg__call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__call with Passflow_mixin_method_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_method_arg__call() {
  p('fixture.dart:30:6 flow_mixin_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Passflow_mixin_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:37:7 Passflow_mixin_method_arg__generic.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__generic with Passflow_mixin_method_arg__generic {}

void flow_mixin_method_arg__generic() {
  p('fixture.dart:44:6 flow_mixin_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg__file {
  int pass(int x) {
    p('fixture.dart:61:7 Passflow_mixin_method_arg__file.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__file with Passflow_mixin_method_arg__file {}

void flow_mixin_method_arg__file() {
  p('fixture.dart:68:6 flow_mixin_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_method_arg__pkg() {
  p('fixture.dart:74:6 flow_mixin_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

mixin Passflow_mixin_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:81:7 Passflow_mixin_method_arg__closure.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__closure with Passflow_mixin_method_arg__closure {}

void flow_mixin_method_arg__closure() {
  p('fixture.dart:88:6 flow_mixin_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:91:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Passflow_mixin_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:103:7 Passflow_mixin_method_arg__iface.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__iface with Passflow_mixin_method_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:115:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_method_arg__iface() {
  p('fixture.dart:125:6 flow_mixin_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Passflow_mixin_method_arg__field {
  int pass(int x) {
    p('fixture.dart:133:7 Passflow_mixin_method_arg__field.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__field with Passflow_mixin_method_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_method_arg__field() {
  p('fixture.dart:144:6 flow_mixin_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__field();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:158:7 Passflow_mixin_method_arg__elem.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__elem with Passflow_mixin_method_arg__elem {}

void flow_mixin_method_arg__elem() {
  p('fixture.dart:165:6 flow_mixin_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__call {
  int pass(int x) {
    p('fixture.dart:178:7 Passctrl_1__call.pass');
    return x;
  }
}
class Hostctrl_1__call with Passctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:185:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:194:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Passctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:201:7 Passctrl_1__generic.pass');
    return x;
  }
}
class Hostctrl_1__generic with Passctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:208:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:214:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__file {
  int pass(int x) {
    p('fixture.dart:225:7 Passctrl_1__file.pass');
    return x;
  }
}
class Hostctrl_1__file with Passctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:232:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:238:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

mixin Passctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:245:7 Passctrl_1__closure.pass');
    return x;
  }
}
class Hostctrl_1__closure with Passctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:252:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:255:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Passctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:267:7 Passctrl_1__iface.pass');
    return x;
  }
}
class Hostctrl_1__iface with Passctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:279:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:289:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Passctrl_1__field {
  int pass(int x) {
    p('fixture.dart:297:7 Passctrl_1__field.pass');
    return x;
  }
}
class Hostctrl_1__field with Passctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:308:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:322:7 Passctrl_1__elem.pass');
    return x;
  }
}
class Hostctrl_1__elem with Passctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:329:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg_string__call {
  String pass(String x) {
    p('fixture.dart:342:10 Passflow_mixin_method_arg_string__call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__call with Passflow_mixin_method_arg_string__call {}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:349:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__call();
  final r = h.pass(a);
  sinkString(r);
}

void flow_mixin_method_arg_string__call() {
  p('fixture.dart:358:6 flow_mixin_method_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

mixin Passflow_mixin_method_arg_string__generic {
  String pass(String x) {
    p('fixture.dart:365:10 Passflow_mixin_method_arg_string__generic.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__generic with Passflow_mixin_method_arg_string__generic {}

void flow_mixin_method_arg_string__generic() {
  p('fixture.dart:372:6 flow_mixin_method_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:378:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passflow_mixin_method_arg_string__file {
  String pass(String x) {
    p('fixture.dart:389:10 Passflow_mixin_method_arg_string__file.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__file with Passflow_mixin_method_arg_string__file {}

void flow_mixin_method_arg_string__file() {
  p('fixture.dart:396:6 flow_mixin_method_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_mixin_method_arg_string__pkg() {
  p('fixture.dart:402:6 flow_mixin_method_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

mixin Passflow_mixin_method_arg_string__closure {
  String pass(String x) {
    p('fixture.dart:409:10 Passflow_mixin_method_arg_string__closure.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__closure with Passflow_mixin_method_arg_string__closure {}

void flow_mixin_method_arg_string__closure() {
  p('fixture.dart:416:6 flow_mixin_method_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:419:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final h = Hostflow_mixin_method_arg_string__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Passflow_mixin_method_arg_string__iface {
  String pass(String x) {
    p('fixture.dart:431:10 Passflow_mixin_method_arg_string__iface.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__iface with Passflow_mixin_method_arg_string__iface {}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:443:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Hostflow_mixin_method_arg_string__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void flow_mixin_method_arg_string__iface() {
  p('fixture.dart:453:6 flow_mixin_method_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

mixin Passflow_mixin_method_arg_string__field {
  String pass(String x) {
    p('fixture.dart:461:10 Passflow_mixin_method_arg_string__field.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__field with Passflow_mixin_method_arg_string__field {}

class CtxBoxSE {
  String f = "";
}

void flow_mixin_method_arg_string__field() {
  p('fixture.dart:472:6 flow_mixin_method_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passflow_mixin_method_arg_string__elem {
  String pass(String x) {
    p('fixture.dart:486:10 Passflow_mixin_method_arg_string__elem.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__elem with Passflow_mixin_method_arg_string__elem {}

void flow_mixin_method_arg_string__elem() {
  p('fixture.dart:493:6 flow_mixin_method_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passctrl_2__call {
  String pass(String x) {
    p('fixture.dart:506:10 Passctrl_2__call.pass');
    return x;
  }
}
class Hostctrl_2__call with Passctrl_2__call {}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:513:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__call();
  final r = h.pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:522:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

mixin Passctrl_2__generic {
  String pass(String x) {
    p('fixture.dart:529:10 Passctrl_2__generic.pass');
    return x;
  }
}
class Hostctrl_2__generic with Passctrl_2__generic {}

void ctrl_2__generic() {
  p('fixture.dart:536:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:542:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passctrl_2__file {
  String pass(String x) {
    p('fixture.dart:553:10 Passctrl_2__file.pass');
    return x;
  }
}
class Hostctrl_2__file with Passctrl_2__file {}

void ctrl_2__file() {
  p('fixture.dart:560:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:566:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

mixin Passctrl_2__closure {
  String pass(String x) {
    p('fixture.dart:573:10 Passctrl_2__closure.pass');
    return x;
  }
}
class Hostctrl_2__closure with Passctrl_2__closure {}

void ctrl_2__closure() {
  p('fixture.dart:580:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:583:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final h = Hostctrl_2__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Passctrl_2__iface {
  String pass(String x) {
    p('fixture.dart:595:10 Passctrl_2__iface.pass');
    return x;
  }
}
class Hostctrl_2__iface with Passctrl_2__iface {}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:607:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Hostctrl_2__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:617:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

mixin Passctrl_2__field {
  String pass(String x) {
    p('fixture.dart:625:10 Passctrl_2__field.pass');
    return x;
  }
}
class Hostctrl_2__field with Passctrl_2__field {}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:636:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passctrl_2__elem {
  String pass(String x) {
    p('fixture.dart:650:10 Passctrl_2__elem.pass');
    return x;
  }
}
class Hostctrl_2__elem with Passctrl_2__elem {}

void ctrl_2__elem() {
  p('fixture.dart:657:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passflow_mixin_method_arg__mixin {
  int pass(int x) {
    p('fixture.dart:670:7 Passflow_mixin_method_arg__mixin.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__mixin with Passflow_mixin_method_arg__mixin {}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:678:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_method_arg__mixin() {
  p('fixture.dart:690:6 flow_mixin_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin Passctrl_1__mixin {
  int pass(int x) {
    p('fixture.dart:698:7 Passctrl_1__mixin.pass');
    return x;
  }
}
class Hostctrl_1__mixin with Passctrl_1__mixin {}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:706:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:718:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin Passflow_mixin_method_arg_string__mixin {
  String pass(String x) {
    p('fixture.dart:726:10 Passflow_mixin_method_arg_string__mixin.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__mixin with Passflow_mixin_method_arg_string__mixin {}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:734:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Hostflow_mixin_method_arg_string__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_mixin_method_arg_string__mixin() {
  p('fixture.dart:746:6 flow_mixin_method_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin Passctrl_2__mixin {
  String pass(String x) {
    p('fixture.dart:754:10 Passctrl_2__mixin.pass');
    return x;
  }
}
class Hostctrl_2__mixin with Passctrl_2__mixin {}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:762:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Hostctrl_2__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:774:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__call': flow_mixin_method_arg__call, 'flow_mixin_method_arg__generic': flow_mixin_method_arg__generic, 'flow_mixin_method_arg__file': flow_mixin_method_arg__file, 'flow_mixin_method_arg__pkg': flow_mixin_method_arg__pkg, 'flow_mixin_method_arg__closure': flow_mixin_method_arg__closure, 'flow_mixin_method_arg__iface': flow_mixin_method_arg__iface, 'flow_mixin_method_arg__field': flow_mixin_method_arg__field, 'flow_mixin_method_arg__elem': flow_mixin_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_method_arg_string__call': flow_mixin_method_arg_string__call, 'flow_mixin_method_arg_string__generic': flow_mixin_method_arg_string__generic, 'flow_mixin_method_arg_string__file': flow_mixin_method_arg_string__file, 'flow_mixin_method_arg_string__pkg': flow_mixin_method_arg_string__pkg, 'flow_mixin_method_arg_string__closure': flow_mixin_method_arg_string__closure, 'flow_mixin_method_arg_string__iface': flow_mixin_method_arg_string__iface, 'flow_mixin_method_arg_string__field': flow_mixin_method_arg_string__field, 'flow_mixin_method_arg_string__elem': flow_mixin_method_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_mixin_method_arg__mixin': flow_mixin_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_mixin_method_arg_string__mixin': flow_mixin_method_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
