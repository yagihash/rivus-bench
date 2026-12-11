import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__call {
  int pass(int x) {
    p('fixture.dart:14:7 Upflow_super_method_arg__call.pass');
    return x;
  }
}
class Downflow_super_method_arg__call extends Upflow_super_method_arg__call {
  @override
  int pass(int x) {
    p('fixture.dart:21:7 Downflow_super_method_arg__call.pass');
    return super.pass(x);
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:27:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__call();
  final r = o.pass(a);
  sink(r);
}

void flow_super_method_arg__call() {
  p('fixture.dart:36:6 flow_super_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Upflow_super_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:43:7 Upflow_super_method_arg__generic.pass');
    return x;
  }
}
class Downflow_super_method_arg__generic extends Upflow_super_method_arg__generic {
  @override
  int pass(int x) {
    p('fixture.dart:50:7 Downflow_super_method_arg__generic.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__generic() {
  p('fixture.dart:56:6 flow_super_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__generic();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg__file {
  int pass(int x) {
    p('fixture.dart:73:7 Upflow_super_method_arg__file.pass');
    return x;
  }
}
class Downflow_super_method_arg__file extends Upflow_super_method_arg__file {
  @override
  int pass(int x) {
    p('fixture.dart:80:7 Downflow_super_method_arg__file.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__file() {
  p('fixture.dart:86:6 flow_super_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_super_method_arg__pkg() {
  p('fixture.dart:92:6 flow_super_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Upflow_super_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:99:7 Upflow_super_method_arg__closure.pass');
    return x;
  }
}
class Downflow_super_method_arg__closure extends Upflow_super_method_arg__closure {
  @override
  int pass(int x) {
    p('fixture.dart:106:7 Downflow_super_method_arg__closure.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__closure() {
  p('fixture.dart:112:6 flow_super_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Upflow_super_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:127:7 Upflow_super_method_arg__iface.pass');
    return x;
  }
}
class Downflow_super_method_arg__iface extends Upflow_super_method_arg__iface {
  @override
  int pass(int x) {
    p('fixture.dart:134:7 Downflow_super_method_arg__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void flow_super_method_arg__iface() {
  p('fixture.dart:155:6 flow_super_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Upflow_super_method_arg__field {
  int pass(int x) {
    p('fixture.dart:163:7 Upflow_super_method_arg__field.pass');
    return x;
  }
}
class Downflow_super_method_arg__field extends Upflow_super_method_arg__field {
  @override
  int pass(int x) {
    p('fixture.dart:170:7 Downflow_super_method_arg__field.pass');
    return super.pass(x);
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_super_method_arg__field() {
  p('fixture.dart:180:6 flow_super_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__field();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:194:7 Upflow_super_method_arg__elem.pass');
    return x;
  }
}
class Downflow_super_method_arg__elem extends Upflow_super_method_arg__elem {
  @override
  int pass(int x) {
    p('fixture.dart:201:7 Downflow_super_method_arg__elem.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__elem() {
  p('fixture.dart:207:6 flow_super_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__elem();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__call {
  int pass(int x) {
    p('fixture.dart:220:7 Upctrl_1__call.pass');
    return x;
  }
}
class Downctrl_1__call extends Upctrl_1__call {
  @override
  int pass(int x) {
    p('fixture.dart:227:7 Downctrl_1__call.pass');
    return super.pass(x);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:233:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  final r = o.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:242:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Upctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:249:7 Upctrl_1__generic.pass');
    return x;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {
  @override
  int pass(int x) {
    p('fixture.dart:256:7 Downctrl_1__generic.pass');
    return super.pass(x);
  }
}

void ctrl_1__generic() {
  p('fixture.dart:262:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:268:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__file {
  int pass(int x) {
    p('fixture.dart:279:7 Upctrl_1__file.pass');
    return x;
  }
}
class Downctrl_1__file extends Upctrl_1__file {
  @override
  int pass(int x) {
    p('fixture.dart:286:7 Downctrl_1__file.pass');
    return super.pass(x);
  }
}

void ctrl_1__file() {
  p('fixture.dart:292:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:298:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Upctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:305:7 Upctrl_1__closure.pass');
    return x;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {
  @override
  int pass(int x) {
    p('fixture.dart:312:7 Downctrl_1__closure.pass');
    return super.pass(x);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:318:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:321:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Upctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:333:7 Upctrl_1__iface.pass');
    return x;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {
  @override
  int pass(int x) {
    p('fixture.dart:340:7 Downctrl_1__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:351:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:361:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Upctrl_1__field {
  int pass(int x) {
    p('fixture.dart:369:7 Upctrl_1__field.pass');
    return x;
  }
}
class Downctrl_1__field extends Upctrl_1__field {
  @override
  int pass(int x) {
    p('fixture.dart:376:7 Downctrl_1__field.pass');
    return super.pass(x);
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:386:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__field();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:400:7 Upctrl_1__elem.pass');
    return x;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {
  @override
  int pass(int x) {
    p('fixture.dart:407:7 Downctrl_1__elem.pass');
    return super.pass(x);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg_string__call {
  String pass(String x) {
    p('fixture.dart:426:10 Upflow_super_method_arg_string__call.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__call extends Upflow_super_method_arg_string__call {
  @override
  String pass(String x) {
    p('fixture.dart:433:10 Downflow_super_method_arg_string__call.pass');
    return super.pass(x);
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:439:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__call();
  final r = o.pass(a);
  sinkString(r);
}

void flow_super_method_arg_string__call() {
  p('fixture.dart:448:6 flow_super_method_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Upflow_super_method_arg_string__generic {
  String pass(String x) {
    p('fixture.dart:455:10 Upflow_super_method_arg_string__generic.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__generic extends Upflow_super_method_arg_string__generic {
  @override
  String pass(String x) {
    p('fixture.dart:462:10 Downflow_super_method_arg_string__generic.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg_string__generic() {
  p('fixture.dart:468:6 flow_super_method_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:474:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__generic();
  final r = o.pass(a);
  sinkString(r);
}

class Upflow_super_method_arg_string__file {
  String pass(String x) {
    p('fixture.dart:485:10 Upflow_super_method_arg_string__file.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__file extends Upflow_super_method_arg_string__file {
  @override
  String pass(String x) {
    p('fixture.dart:492:10 Downflow_super_method_arg_string__file.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg_string__file() {
  p('fixture.dart:498:6 flow_super_method_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_super_method_arg_string__pkg() {
  p('fixture.dart:504:6 flow_super_method_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Upflow_super_method_arg_string__closure {
  String pass(String x) {
    p('fixture.dart:511:10 Upflow_super_method_arg_string__closure.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__closure extends Upflow_super_method_arg_string__closure {
  @override
  String pass(String x) {
    p('fixture.dart:518:10 Downflow_super_method_arg_string__closure.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg_string__closure() {
  p('fixture.dart:524:6 flow_super_method_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:527:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_super_method_arg_string__closure();
    final r = o.pass(a);
    sinkString(r);
  };
  ctxCl();
}

class Upflow_super_method_arg_string__iface {
  String pass(String x) {
    p('fixture.dart:539:10 Upflow_super_method_arg_string__iface.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__iface extends Upflow_super_method_arg_string__iface {
  @override
  String pass(String x) {
    p('fixture.dart:546:10 Downflow_super_method_arg_string__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:557:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_super_method_arg_string__iface();
    final r = o.pass(a);
    sinkString(r);
  }
}

void flow_super_method_arg_string__iface() {
  p('fixture.dart:567:6 flow_super_method_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Upflow_super_method_arg_string__field {
  String pass(String x) {
    p('fixture.dart:575:10 Upflow_super_method_arg_string__field.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__field extends Upflow_super_method_arg_string__field {
  @override
  String pass(String x) {
    p('fixture.dart:582:10 Downflow_super_method_arg_string__field.pass');
    return super.pass(x);
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_super_method_arg_string__field() {
  p('fixture.dart:592:6 flow_super_method_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__field();
  final r = o.pass(a);
  sinkString(r);
}

class Upflow_super_method_arg_string__elem {
  String pass(String x) {
    p('fixture.dart:606:10 Upflow_super_method_arg_string__elem.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__elem extends Upflow_super_method_arg_string__elem {
  @override
  String pass(String x) {
    p('fixture.dart:613:10 Downflow_super_method_arg_string__elem.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg_string__elem() {
  p('fixture.dart:619:6 flow_super_method_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__elem();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_2__call {
  String pass(String x) {
    p('fixture.dart:632:10 Upctrl_2__call.pass');
    return x;
  }
}
class Downctrl_2__call extends Upctrl_2__call {
  @override
  String pass(String x) {
    p('fixture.dart:639:10 Downctrl_2__call.pass');
    return super.pass(x);
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:645:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__call();
  final r = o.pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:654:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Upctrl_2__generic {
  String pass(String x) {
    p('fixture.dart:661:10 Upctrl_2__generic.pass');
    return x;
  }
}
class Downctrl_2__generic extends Upctrl_2__generic {
  @override
  String pass(String x) {
    p('fixture.dart:668:10 Downctrl_2__generic.pass');
    return super.pass(x);
  }
}

void ctrl_2__generic() {
  p('fixture.dart:674:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:680:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__generic();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_2__file {
  String pass(String x) {
    p('fixture.dart:691:10 Upctrl_2__file.pass');
    return x;
  }
}
class Downctrl_2__file extends Upctrl_2__file {
  @override
  String pass(String x) {
    p('fixture.dart:698:10 Downctrl_2__file.pass');
    return super.pass(x);
  }
}

void ctrl_2__file() {
  p('fixture.dart:704:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:710:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Upctrl_2__closure {
  String pass(String x) {
    p('fixture.dart:717:10 Upctrl_2__closure.pass');
    return x;
  }
}
class Downctrl_2__closure extends Upctrl_2__closure {
  @override
  String pass(String x) {
    p('fixture.dart:724:10 Downctrl_2__closure.pass');
    return super.pass(x);
  }
}

void ctrl_2__closure() {
  p('fixture.dart:730:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:733:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__closure();
    final r = o.pass(a);
    sinkString(r);
  };
  ctxCl();
}

class Upctrl_2__iface {
  String pass(String x) {
    p('fixture.dart:745:10 Upctrl_2__iface.pass');
    return x;
  }
}
class Downctrl_2__iface extends Upctrl_2__iface {
  @override
  String pass(String x) {
    p('fixture.dart:752:10 Downctrl_2__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:763:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__iface();
    final r = o.pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:773:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Upctrl_2__field {
  String pass(String x) {
    p('fixture.dart:781:10 Upctrl_2__field.pass');
    return x;
  }
}
class Downctrl_2__field extends Upctrl_2__field {
  @override
  String pass(String x) {
    p('fixture.dart:788:10 Downctrl_2__field.pass');
    return super.pass(x);
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:798:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__field();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_2__elem {
  String pass(String x) {
    p('fixture.dart:812:10 Upctrl_2__elem.pass');
    return x;
  }
}
class Downctrl_2__elem extends Upctrl_2__elem {
  @override
  String pass(String x) {
    p('fixture.dart:819:10 Downctrl_2__elem.pass');
    return super.pass(x);
  }
}

void ctrl_2__elem() {
  p('fixture.dart:825:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__elem();
  final r = o.pass(a);
  sinkString(r);
}

class Upflow_super_method_arg__mixin {
  int pass(int x) {
    p('fixture.dart:838:7 Upflow_super_method_arg__mixin.pass');
    return x;
  }
}
class Downflow_super_method_arg__mixin extends Upflow_super_method_arg__mixin {
  @override
  int pass(int x) {
    p('fixture.dart:845:7 Downflow_super_method_arg__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:852:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__mixin();
    final r = o.pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_super_method_arg__mixin() {
  p('fixture.dart:864:6 flow_super_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Upctrl_1__mixin {
  int pass(int x) {
    p('fixture.dart:872:7 Upctrl_1__mixin.pass');
    return x;
  }
}
class Downctrl_1__mixin extends Upctrl_1__mixin {
  @override
  int pass(int x) {
    p('fixture.dart:879:7 Downctrl_1__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:886:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__mixin();
    final r = o.pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:898:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Upflow_super_method_arg_string__mixin {
  String pass(String x) {
    p('fixture.dart:906:10 Upflow_super_method_arg_string__mixin.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__mixin extends Upflow_super_method_arg_string__mixin {
  @override
  String pass(String x) {
    p('fixture.dart:913:10 Downflow_super_method_arg_string__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:920:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_super_method_arg_string__mixin();
    final r = o.pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_super_method_arg_string__mixin() {
  p('fixture.dart:932:6 flow_super_method_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Upctrl_2__mixin {
  String pass(String x) {
    p('fixture.dart:940:10 Upctrl_2__mixin.pass');
    return x;
  }
}
class Downctrl_2__mixin extends Upctrl_2__mixin {
  @override
  String pass(String x) {
    p('fixture.dart:947:10 Downctrl_2__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:954:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__mixin();
    final r = o.pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:966:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__call': flow_super_method_arg__call, 'flow_super_method_arg__generic': flow_super_method_arg__generic, 'flow_super_method_arg__file': flow_super_method_arg__file, 'flow_super_method_arg__pkg': flow_super_method_arg__pkg, 'flow_super_method_arg__closure': flow_super_method_arg__closure, 'flow_super_method_arg__iface': flow_super_method_arg__iface, 'flow_super_method_arg__field': flow_super_method_arg__field, 'flow_super_method_arg__elem': flow_super_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_super_method_arg_string__call': flow_super_method_arg_string__call, 'flow_super_method_arg_string__generic': flow_super_method_arg_string__generic, 'flow_super_method_arg_string__file': flow_super_method_arg_string__file, 'flow_super_method_arg_string__pkg': flow_super_method_arg_string__pkg, 'flow_super_method_arg_string__closure': flow_super_method_arg_string__closure, 'flow_super_method_arg_string__iface': flow_super_method_arg_string__iface, 'flow_super_method_arg_string__field': flow_super_method_arg_string__field, 'flow_super_method_arg_string__elem': flow_super_method_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_super_method_arg__mixin': flow_super_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_super_method_arg_string__mixin': flow_super_method_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
