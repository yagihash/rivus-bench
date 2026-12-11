import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Wmflow_mixin_super_arg__call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__call with Wmflow_mixin_super_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_super_arg__call() {
  p('fixture.dart:31:6 flow_mixin_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Wmflow_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:38:7 Wmflow_mixin_super_arg__generic.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__generic with Wmflow_mixin_super_arg__generic {}

void flow_mixin_super_arg__generic() {
  p('fixture.dart:46:6 flow_mixin_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__file {
  int pass(int v) {
    p('fixture.dart:63:7 Wmflow_mixin_super_arg__file.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__file with Wmflow_mixin_super_arg__file {}

void flow_mixin_super_arg__file() {
  p('fixture.dart:71:6 flow_mixin_super_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_super_arg__pkg() {
  p('fixture.dart:77:6 flow_mixin_super_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

mixin Wmflow_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:84:7 Wmflow_mixin_super_arg__closure.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__closure with Wmflow_mixin_super_arg__closure {}

void flow_mixin_super_arg__closure() {
  p('fixture.dart:92:6 flow_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmflow_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:107:7 Wmflow_mixin_super_arg__iface.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__iface with Wmflow_mixin_super_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_super_arg__iface() {
  p('fixture.dart:130:6 flow_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Wmflow_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:138:7 Wmflow_mixin_super_arg__field.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__field with Wmflow_mixin_super_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_super_arg__field() {
  p('fixture.dart:150:6 flow_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:164:7 Wmflow_mixin_super_arg__elem.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__elem with Wmflow_mixin_super_arg__elem {}

void flow_mixin_super_arg__elem() {
  p('fixture.dart:172:6 flow_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__call {
  int pass(int v) {
    p('fixture.dart:185:7 Wmctrl_1__call.pass');
    return v;
  }
}

class Whctrl_1__call with Wmctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:193:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:202:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Wmctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:209:7 Wmctrl_1__generic.pass');
    return v;
  }
}

class Whctrl_1__generic with Wmctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:217:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:223:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__file {
  int pass(int v) {
    p('fixture.dart:234:7 Wmctrl_1__file.pass');
    return v;
  }
}

class Whctrl_1__file with Wmctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:242:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:248:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

mixin Wmctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:255:7 Wmctrl_1__closure.pass');
    return v;
  }
}

class Whctrl_1__closure with Wmctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:263:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:278:7 Wmctrl_1__iface.pass');
    return v;
  }
}

class Whctrl_1__iface with Wmctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:301:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Wmctrl_1__field {
  int pass(int v) {
    p('fixture.dart:309:7 Wmctrl_1__field.pass');
    return v;
  }
}

class Whctrl_1__field with Wmctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:321:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:335:7 Wmctrl_1__elem.pass');
    return v;
  }
}

class Whctrl_1__elem with Wmctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:343:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg_string__call {
  String pass(String v) {
    p('fixture.dart:356:10 Wmflow_mixin_super_arg_string__call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__call with Wmflow_mixin_super_arg_string__call {}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:364:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__call();
  final r = h.pass(a);
  sinkString(r);
}

void flow_mixin_super_arg_string__call() {
  p('fixture.dart:373:6 flow_mixin_super_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

mixin Wmflow_mixin_super_arg_string__generic {
  String pass(String v) {
    p('fixture.dart:380:10 Wmflow_mixin_super_arg_string__generic.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__generic with Wmflow_mixin_super_arg_string__generic {}

void flow_mixin_super_arg_string__generic() {
  p('fixture.dart:388:6 flow_mixin_super_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:394:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmflow_mixin_super_arg_string__file {
  String pass(String v) {
    p('fixture.dart:405:10 Wmflow_mixin_super_arg_string__file.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__file with Wmflow_mixin_super_arg_string__file {}

void flow_mixin_super_arg_string__file() {
  p('fixture.dart:413:6 flow_mixin_super_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_mixin_super_arg_string__pkg() {
  p('fixture.dart:419:6 flow_mixin_super_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

mixin Wmflow_mixin_super_arg_string__closure {
  String pass(String v) {
    p('fixture.dart:426:10 Wmflow_mixin_super_arg_string__closure.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__closure with Wmflow_mixin_super_arg_string__closure {}

void flow_mixin_super_arg_string__closure() {
  p('fixture.dart:434:6 flow_mixin_super_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:437:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final h = Whflow_mixin_super_arg_string__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Wmflow_mixin_super_arg_string__iface {
  String pass(String v) {
    p('fixture.dart:449:10 Wmflow_mixin_super_arg_string__iface.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__iface with Wmflow_mixin_super_arg_string__iface {}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:462:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Whflow_mixin_super_arg_string__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void flow_mixin_super_arg_string__iface() {
  p('fixture.dart:472:6 flow_mixin_super_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

mixin Wmflow_mixin_super_arg_string__field {
  String pass(String v) {
    p('fixture.dart:480:10 Wmflow_mixin_super_arg_string__field.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__field with Wmflow_mixin_super_arg_string__field {}

class CtxBoxSE {
  String f = "";
}

void flow_mixin_super_arg_string__field() {
  p('fixture.dart:492:6 flow_mixin_super_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmflow_mixin_super_arg_string__elem {
  String pass(String v) {
    p('fixture.dart:506:10 Wmflow_mixin_super_arg_string__elem.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__elem with Wmflow_mixin_super_arg_string__elem {}

void flow_mixin_super_arg_string__elem() {
  p('fixture.dart:514:6 flow_mixin_super_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmctrl_2__call {
  String pass(String v) {
    p('fixture.dart:527:10 Wmctrl_2__call.pass');
    return v;
  }
}

class Whctrl_2__call with Wmctrl_2__call {}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:535:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__call();
  final r = h.pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:544:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

mixin Wmctrl_2__generic {
  String pass(String v) {
    p('fixture.dart:551:10 Wmctrl_2__generic.pass');
    return v;
  }
}

class Whctrl_2__generic with Wmctrl_2__generic {}

void ctrl_2__generic() {
  p('fixture.dart:559:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:565:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmctrl_2__file {
  String pass(String v) {
    p('fixture.dart:576:10 Wmctrl_2__file.pass');
    return v;
  }
}

class Whctrl_2__file with Wmctrl_2__file {}

void ctrl_2__file() {
  p('fixture.dart:584:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:590:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

mixin Wmctrl_2__closure {
  String pass(String v) {
    p('fixture.dart:597:10 Wmctrl_2__closure.pass');
    return v;
  }
}

class Whctrl_2__closure with Wmctrl_2__closure {}

void ctrl_2__closure() {
  p('fixture.dart:605:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:608:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final h = Whctrl_2__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Wmctrl_2__iface {
  String pass(String v) {
    p('fixture.dart:620:10 Wmctrl_2__iface.pass');
    return v;
  }
}

class Whctrl_2__iface with Wmctrl_2__iface {}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:633:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Whctrl_2__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:643:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

mixin Wmctrl_2__field {
  String pass(String v) {
    p('fixture.dart:651:10 Wmctrl_2__field.pass');
    return v;
  }
}

class Whctrl_2__field with Wmctrl_2__field {}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:663:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmctrl_2__elem {
  String pass(String v) {
    p('fixture.dart:677:10 Wmctrl_2__elem.pass');
    return v;
  }
}

class Whctrl_2__elem with Wmctrl_2__elem {}

void ctrl_2__elem() {
  p('fixture.dart:685:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmflow_mixin_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:698:7 Wmflow_mixin_super_arg__mixin.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__mixin with Wmflow_mixin_super_arg__mixin {}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:707:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_super_arg__mixin() {
  p('fixture.dart:719:6 flow_mixin_super_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin Wmctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:727:7 Wmctrl_1__mixin.pass');
    return v;
  }
}

class Whctrl_1__mixin with Wmctrl_1__mixin {}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:736:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:748:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin Wmflow_mixin_super_arg_string__mixin {
  String pass(String v) {
    p('fixture.dart:756:10 Wmflow_mixin_super_arg_string__mixin.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__mixin with Wmflow_mixin_super_arg_string__mixin {}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:765:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Whflow_mixin_super_arg_string__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_mixin_super_arg_string__mixin() {
  p('fixture.dart:777:6 flow_mixin_super_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin Wmctrl_2__mixin {
  String pass(String v) {
    p('fixture.dart:785:10 Wmctrl_2__mixin.pass');
    return v;
  }
}

class Whctrl_2__mixin with Wmctrl_2__mixin {}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:794:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Whctrl_2__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:806:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__call': flow_mixin_super_arg__call, 'flow_mixin_super_arg__generic': flow_mixin_super_arg__generic, 'flow_mixin_super_arg__file': flow_mixin_super_arg__file, 'flow_mixin_super_arg__pkg': flow_mixin_super_arg__pkg, 'flow_mixin_super_arg__closure': flow_mixin_super_arg__closure, 'flow_mixin_super_arg__iface': flow_mixin_super_arg__iface, 'flow_mixin_super_arg__field': flow_mixin_super_arg__field, 'flow_mixin_super_arg__elem': flow_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_super_arg_string__call': flow_mixin_super_arg_string__call, 'flow_mixin_super_arg_string__generic': flow_mixin_super_arg_string__generic, 'flow_mixin_super_arg_string__file': flow_mixin_super_arg_string__file, 'flow_mixin_super_arg_string__pkg': flow_mixin_super_arg_string__pkg, 'flow_mixin_super_arg_string__closure': flow_mixin_super_arg_string__closure, 'flow_mixin_super_arg_string__iface': flow_mixin_super_arg_string__iface, 'flow_mixin_super_arg_string__field': flow_mixin_super_arg_string__field, 'flow_mixin_super_arg_string__elem': flow_mixin_super_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_mixin_super_arg__mixin': flow_mixin_super_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_mixin_super_arg_string__mixin': flow_mixin_super_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
