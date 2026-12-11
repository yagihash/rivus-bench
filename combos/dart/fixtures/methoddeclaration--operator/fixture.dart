import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:15:16 Opflow_operator_receiver_field__call.+');
    return n + o;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void flow_operator_receiver_field__call() {
  p('fixture.dart:32:6 flow_operator_receiver_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Opflow_operator_receiver_field__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:40:16 Opflow_operator_receiver_field__generic.+');
    return n + o;
  }
}

void flow_operator_receiver_field__generic() {
  p('fixture.dart:46:6 flow_operator_receiver_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:66:16 Opflow_operator_receiver_field__file.+');
    return n + o;
  }
}

void flow_operator_receiver_field__file() {
  p('fixture.dart:72:6 flow_operator_receiver_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_operator_receiver_field__pkg() {
  p('fixture.dart:78:6 flow_operator_receiver_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Opflow_operator_receiver_field__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:86:16 Opflow_operator_receiver_field__closure.+');
    return n + o;
  }
}

void flow_operator_receiver_field__closure() {
  p('fixture.dart:92:6 flow_operator_receiver_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__closure();
    o.n = a;
    final r = o + b;
    sink(r);
  };
  ctxCl();
}

class Opflow_operator_receiver_field__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:110:16 Opflow_operator_receiver_field__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__iface();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

void flow_operator_receiver_field__iface() {
  p('fixture.dart:133:6 flow_operator_receiver_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Opflow_operator_receiver_field__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:142:16 Opflow_operator_receiver_field__field.+');
    return n + o;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_operator_receiver_field__field() {
  p('fixture.dart:152:6 flow_operator_receiver_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__field();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:169:16 Opflow_operator_receiver_field__elem.+');
    return n + o;
  }
}

void flow_operator_receiver_field__elem() {
  p('fixture.dart:175:6 flow_operator_receiver_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__elem();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:191:16 Opctrl_1__call.+');
    return n + o;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:197:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:208:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Opctrl_1__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:216:16 Opctrl_1__generic.+');
    return n + o;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:222:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:228:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:242:16 Opctrl_1__file.+');
    return n + o;
  }
}

void ctrl_1__file() {
  p('fixture.dart:248:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:254:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Opctrl_1__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:262:16 Opctrl_1__closure.+');
    return n + o;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:268:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:271:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__closure();
    o.n = a;
    final r = o + b;
    sink(r);
  };
  ctxCl();
}

class Opctrl_1__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:286:16 Opctrl_1__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:297:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__iface();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:309:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Opctrl_1__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:318:16 Opctrl_1__field.+');
    return n + o;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__field();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:345:16 Opctrl_1__elem.+');
    return n + o;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:351:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__elem();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field_string__call {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:367:19 Opflow_operator_receiver_field_string__call.+');
    return n + o;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:373:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__call();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

void flow_operator_receiver_field_string__call() {
  p('fixture.dart:384:6 flow_operator_receiver_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Opflow_operator_receiver_field_string__generic {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:392:19 Opflow_operator_receiver_field_string__generic.+');
    return n + o;
  }
}

void flow_operator_receiver_field_string__generic() {
  p('fixture.dart:398:6 flow_operator_receiver_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:404:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__generic();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opflow_operator_receiver_field_string__file {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:418:19 Opflow_operator_receiver_field_string__file.+');
    return n + o;
  }
}

void flow_operator_receiver_field_string__file() {
  p('fixture.dart:424:6 flow_operator_receiver_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_operator_receiver_field_string__pkg() {
  p('fixture.dart:430:6 flow_operator_receiver_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Opflow_operator_receiver_field_string__closure {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:438:19 Opflow_operator_receiver_field_string__closure.+');
    return n + o;
  }
}

void flow_operator_receiver_field_string__closure() {
  p('fixture.dart:444:6 flow_operator_receiver_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:447:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__closure();
    o.n = a;
    final r = o + b;
    sinkString(r);
  };
  ctxCl();
}

class Opflow_operator_receiver_field_string__iface {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:462:19 Opflow_operator_receiver_field_string__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:473:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__iface();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

void flow_operator_receiver_field_string__iface() {
  p('fixture.dart:485:6 flow_operator_receiver_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Opflow_operator_receiver_field_string__field {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:494:19 Opflow_operator_receiver_field_string__field.+');
    return n + o;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_operator_receiver_field_string__field() {
  p('fixture.dart:504:6 flow_operator_receiver_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__field();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opflow_operator_receiver_field_string__elem {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:521:19 Opflow_operator_receiver_field_string__elem.+');
    return n + o;
  }
}

void flow_operator_receiver_field_string__elem() {
  p('fixture.dart:527:6 flow_operator_receiver_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__elem();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_2__call {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:543:19 Opctrl_2__call.+');
    return n + o;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:549:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__call();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:560:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Opctrl_2__generic {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:568:19 Opctrl_2__generic.+');
    return n + o;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:574:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:580:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__generic();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_2__file {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:594:19 Opctrl_2__file.+');
    return n + o;
  }
}

void ctrl_2__file() {
  p('fixture.dart:600:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:606:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Opctrl_2__closure {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:614:19 Opctrl_2__closure.+');
    return n + o;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:620:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:623:17 func-lit');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__closure();
    o.n = a;
    final r = o + b;
    sinkString(r);
  };
  ctxCl();
}

class Opctrl_2__iface {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:638:19 Opctrl_2__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:649:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__iface();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:661:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Opctrl_2__field {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:670:19 Opctrl_2__field.+');
    return n + o;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:680:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__field();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_2__elem {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:697:19 Opctrl_2__elem.+');
    return n + o;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:703:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__elem();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opflow_operator_receiver_field__mixin {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:719:16 Opflow_operator_receiver_field__mixin.+');
    return n + o;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:726:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__mixin();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_operator_receiver_field__mixin() {
  p('fixture.dart:740:6 flow_operator_receiver_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Opctrl_1__mixin {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:749:16 Opctrl_1__mixin.+');
    return n + o;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:756:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__mixin();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:770:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Opflow_operator_receiver_field_string__mixin {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:779:19 Opflow_operator_receiver_field_string__mixin.+');
    return n + o;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:786:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final o = Opflow_operator_receiver_field_string__mixin();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_operator_receiver_field_string__mixin() {
  p('fixture.dart:800:6 flow_operator_receiver_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Opctrl_2__mixin {
  String n = "";
  String operator +(String o) {
    p('fixture.dart:809:19 Opctrl_2__mixin.+');
    return n + o;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:816:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final o = Opctrl_2__mixin();
    o.n = a;
    final r = o + b;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:830:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__call': flow_operator_receiver_field__call, 'flow_operator_receiver_field__generic': flow_operator_receiver_field__generic, 'flow_operator_receiver_field__file': flow_operator_receiver_field__file, 'flow_operator_receiver_field__pkg': flow_operator_receiver_field__pkg, 'flow_operator_receiver_field__closure': flow_operator_receiver_field__closure, 'flow_operator_receiver_field__iface': flow_operator_receiver_field__iface, 'flow_operator_receiver_field__field': flow_operator_receiver_field__field, 'flow_operator_receiver_field__elem': flow_operator_receiver_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_operator_receiver_field_string__call': flow_operator_receiver_field_string__call, 'flow_operator_receiver_field_string__generic': flow_operator_receiver_field_string__generic, 'flow_operator_receiver_field_string__file': flow_operator_receiver_field_string__file, 'flow_operator_receiver_field_string__pkg': flow_operator_receiver_field_string__pkg, 'flow_operator_receiver_field_string__closure': flow_operator_receiver_field_string__closure, 'flow_operator_receiver_field_string__iface': flow_operator_receiver_field_string__iface, 'flow_operator_receiver_field_string__field': flow_operator_receiver_field_string__field, 'flow_operator_receiver_field_string__elem': flow_operator_receiver_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_operator_receiver_field__mixin': flow_operator_receiver_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_operator_receiver_field_string__mixin': flow_operator_receiver_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
