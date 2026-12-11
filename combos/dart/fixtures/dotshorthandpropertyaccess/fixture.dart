import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__call {
  final int n;
  Dshflow_static_field__call(this.n);
  static Dshflow_static_field__call last = Dshflow_static_field__call(0);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__call.last = Dshflow_static_field__call(a);
  final Dshflow_static_field__call b = .last;
  sink(b.n);
}

void flow_static_field__call() {
  p('fixture.dart:28:6 flow_static_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_static_field__generic {
  final int n;
  Dshflow_static_field__generic(this.n);
  static Dshflow_static_field__generic last = Dshflow_static_field__generic(0);
}

void flow_static_field__generic() {
  p('fixture.dart:40:6 flow_static_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__generic.last = Dshflow_static_field__generic(a);
  final Dshflow_static_field__generic b = .last;
  sink(b.n);
}

class Dshflow_static_field__file {
  final int n;
  Dshflow_static_field__file(this.n);
  static Dshflow_static_field__file last = Dshflow_static_field__file(0);
}

void flow_static_field__file() {
  p('fixture.dart:62:6 flow_static_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_static_field__pkg() {
  p('fixture.dart:68:6 flow_static_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Dshflow_static_field__closure {
  final int n;
  Dshflow_static_field__closure(this.n);
  static Dshflow_static_field__closure last = Dshflow_static_field__closure(0);
}

void flow_static_field__closure() {
  p('fixture.dart:80:6 flow_static_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__closure.last = Dshflow_static_field__closure(a);
    final Dshflow_static_field__closure b = .last;
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_static_field__iface {
  final int n;
  Dshflow_static_field__iface(this.n);
  static Dshflow_static_field__iface last = Dshflow_static_field__iface(0);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__iface.last = Dshflow_static_field__iface(a);
    final Dshflow_static_field__iface b = .last;
    sink(b.n);
  }
}

void flow_static_field__iface() {
  p('fixture.dart:115:6 flow_static_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_static_field__field {
  final int n;
  Dshflow_static_field__field(this.n);
  static Dshflow_static_field__field last = Dshflow_static_field__field(0);
}

class CtxBoxE {
  int f = 0;
}

void flow_static_field__field() {
  p('fixture.dart:132:6 flow_static_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__field.last = Dshflow_static_field__field(a);
  final Dshflow_static_field__field b = .last;
  sink(b.n);
}

class Dshflow_static_field__elem {
  final int n;
  Dshflow_static_field__elem(this.n);
  static Dshflow_static_field__elem last = Dshflow_static_field__elem(0);
}

void flow_static_field__elem() {
  p('fixture.dart:151:6 flow_static_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__elem.last = Dshflow_static_field__elem(a);
  final Dshflow_static_field__elem b = .last;
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call last = Dshctrl_1__call(0);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:169:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__call.last = Dshctrl_1__call(a);
  final Dshctrl_1__call b = .last;
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic last = Dshctrl_1__generic(0);
}

void ctrl_1__generic() {
  p('fixture.dart:190:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:196:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__generic.last = Dshctrl_1__generic(a);
  final Dshctrl_1__generic b = .last;
  sink(b.n);
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
  static Dshctrl_1__file last = Dshctrl_1__file(0);
}

void ctrl_1__file() {
  p('fixture.dart:212:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:218:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure last = Dshctrl_1__closure(0);
}

void ctrl_1__closure() {
  p('fixture.dart:230:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:233:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__closure.last = Dshctrl_1__closure(a);
    final Dshctrl_1__closure b = .last;
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface last = Dshctrl_1__iface(0);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__iface.last = Dshctrl_1__iface(a);
    final Dshctrl_1__iface b = .last;
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:265:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field last = Dshctrl_1__field(0);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:282:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__field.last = Dshctrl_1__field(a);
  final Dshctrl_1__field b = .last;
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem last = Dshctrl_1__elem(0);
}

void ctrl_1__elem() {
  p('fixture.dart:301:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__elem.last = Dshctrl_1__elem(a);
  final Dshctrl_1__elem b = .last;
  sink(b.n);
}

class Dshflow_static_field_string__call {
  final String n;
  Dshflow_static_field_string__call(this.n);
  static Dshflow_static_field_string__call last = Dshflow_static_field_string__call("");
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:319:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__call.last = Dshflow_static_field_string__call(a);
  final Dshflow_static_field_string__call b = .last;
  sinkString(b.n);
}

void flow_static_field_string__call() {
  p('fixture.dart:328:6 flow_static_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Dshflow_static_field_string__generic {
  final String n;
  Dshflow_static_field_string__generic(this.n);
  static Dshflow_static_field_string__generic last = Dshflow_static_field_string__generic("");
}

void flow_static_field_string__generic() {
  p('fixture.dart:340:6 flow_static_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:346:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__generic.last = Dshflow_static_field_string__generic(a);
  final Dshflow_static_field_string__generic b = .last;
  sinkString(b.n);
}

class Dshflow_static_field_string__file {
  final String n;
  Dshflow_static_field_string__file(this.n);
  static Dshflow_static_field_string__file last = Dshflow_static_field_string__file("");
}

void flow_static_field_string__file() {
  p('fixture.dart:362:6 flow_static_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_static_field_string__pkg() {
  p('fixture.dart:368:6 flow_static_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Dshflow_static_field_string__closure {
  final String n;
  Dshflow_static_field_string__closure(this.n);
  static Dshflow_static_field_string__closure last = Dshflow_static_field_string__closure("");
}

void flow_static_field_string__closure() {
  p('fixture.dart:380:6 flow_static_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:383:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    Dshflow_static_field_string__closure.last = Dshflow_static_field_string__closure(a);
    final Dshflow_static_field_string__closure b = .last;
    sinkString(b.n);
  };
  ctxCl();
}

class Dshflow_static_field_string__iface {
  final String n;
  Dshflow_static_field_string__iface(this.n);
  static Dshflow_static_field_string__iface last = Dshflow_static_field_string__iface("");
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:405:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    Dshflow_static_field_string__iface.last = Dshflow_static_field_string__iface(a);
    final Dshflow_static_field_string__iface b = .last;
    sinkString(b.n);
  }
}

void flow_static_field_string__iface() {
  p('fixture.dart:415:6 flow_static_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Dshflow_static_field_string__field {
  final String n;
  Dshflow_static_field_string__field(this.n);
  static Dshflow_static_field_string__field last = Dshflow_static_field_string__field("");
}

class CtxBoxSE {
  String f = "";
}

void flow_static_field_string__field() {
  p('fixture.dart:432:6 flow_static_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__field.last = Dshflow_static_field_string__field(a);
  final Dshflow_static_field_string__field b = .last;
  sinkString(b.n);
}

class Dshflow_static_field_string__elem {
  final String n;
  Dshflow_static_field_string__elem(this.n);
  static Dshflow_static_field_string__elem last = Dshflow_static_field_string__elem("");
}

void flow_static_field_string__elem() {
  p('fixture.dart:451:6 flow_static_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__elem.last = Dshflow_static_field_string__elem(a);
  final Dshflow_static_field_string__elem b = .last;
  sinkString(b.n);
}

class Dshctrl_2__call {
  final String n;
  Dshctrl_2__call(this.n);
  static Dshctrl_2__call last = Dshctrl_2__call("");
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:469:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__call.last = Dshctrl_2__call(a);
  final Dshctrl_2__call b = .last;
  sinkString(b.n);
}

void ctrl_2__call() {
  p('fixture.dart:478:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Dshctrl_2__generic {
  final String n;
  Dshctrl_2__generic(this.n);
  static Dshctrl_2__generic last = Dshctrl_2__generic("");
}

void ctrl_2__generic() {
  p('fixture.dart:490:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:496:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__generic.last = Dshctrl_2__generic(a);
  final Dshctrl_2__generic b = .last;
  sinkString(b.n);
}

class Dshctrl_2__file {
  final String n;
  Dshctrl_2__file(this.n);
  static Dshctrl_2__file last = Dshctrl_2__file("");
}

void ctrl_2__file() {
  p('fixture.dart:512:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:518:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Dshctrl_2__closure {
  final String n;
  Dshctrl_2__closure(this.n);
  static Dshctrl_2__closure last = Dshctrl_2__closure("");
}

void ctrl_2__closure() {
  p('fixture.dart:530:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:533:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    Dshctrl_2__closure.last = Dshctrl_2__closure(a);
    final Dshctrl_2__closure b = .last;
    sinkString(b.n);
  };
  ctxCl();
}

class Dshctrl_2__iface {
  final String n;
  Dshctrl_2__iface(this.n);
  static Dshctrl_2__iface last = Dshctrl_2__iface("");
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:555:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    Dshctrl_2__iface.last = Dshctrl_2__iface(a);
    final Dshctrl_2__iface b = .last;
    sinkString(b.n);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:565:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Dshctrl_2__field {
  final String n;
  Dshctrl_2__field(this.n);
  static Dshctrl_2__field last = Dshctrl_2__field("");
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:582:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__field.last = Dshctrl_2__field(a);
  final Dshctrl_2__field b = .last;
  sinkString(b.n);
}

class Dshctrl_2__elem {
  final String n;
  Dshctrl_2__elem(this.n);
  static Dshctrl_2__elem last = Dshctrl_2__elem("");
}

void ctrl_2__elem() {
  p('fixture.dart:601:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__elem.last = Dshctrl_2__elem(a);
  final Dshctrl_2__elem b = .last;
  sinkString(b.n);
}

class Dshflow_static_field__mixin {
  final int n;
  Dshflow_static_field__mixin(this.n);
  static Dshflow_static_field__mixin last = Dshflow_static_field__mixin(0);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:620:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__mixin.last = Dshflow_static_field__mixin(a);
    final Dshflow_static_field__mixin b = .last;
    sink(b.n);
  }
}

class CtxHostE with CtxMixinE {}

void flow_static_field__mixin() {
  p('fixture.dart:632:6 flow_static_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Dshctrl_1__mixin {
  final int n;
  Dshctrl_1__mixin(this.n);
  static Dshctrl_1__mixin last = Dshctrl_1__mixin(0);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:646:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__mixin.last = Dshctrl_1__mixin(a);
    final Dshctrl_1__mixin b = .last;
    sink(b.n);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:658:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Dshflow_static_field_string__mixin {
  final String n;
  Dshflow_static_field_string__mixin(this.n);
  static Dshflow_static_field_string__mixin last = Dshflow_static_field_string__mixin("");
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:672:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    Dshflow_static_field_string__mixin.last = Dshflow_static_field_string__mixin(a);
    final Dshflow_static_field_string__mixin b = .last;
    sinkString(b.n);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_static_field_string__mixin() {
  p('fixture.dart:684:6 flow_static_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Dshctrl_2__mixin {
  final String n;
  Dshctrl_2__mixin(this.n);
  static Dshctrl_2__mixin last = Dshctrl_2__mixin("");
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:698:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    Dshctrl_2__mixin.last = Dshctrl_2__mixin(a);
    final Dshctrl_2__mixin b = .last;
    sinkString(b.n);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:710:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__call': flow_static_field__call, 'flow_static_field__generic': flow_static_field__generic, 'flow_static_field__file': flow_static_field__file, 'flow_static_field__pkg': flow_static_field__pkg, 'flow_static_field__closure': flow_static_field__closure, 'flow_static_field__iface': flow_static_field__iface, 'flow_static_field__field': flow_static_field__field, 'flow_static_field__elem': flow_static_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_static_field_string__call': flow_static_field_string__call, 'flow_static_field_string__generic': flow_static_field_string__generic, 'flow_static_field_string__file': flow_static_field_string__file, 'flow_static_field_string__pkg': flow_static_field_string__pkg, 'flow_static_field_string__closure': flow_static_field_string__closure, 'flow_static_field_string__iface': flow_static_field_string__iface, 'flow_static_field_string__field': flow_static_field_string__field, 'flow_static_field_string__elem': flow_static_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_static_field__mixin': flow_static_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_static_field_string__mixin': flow_static_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
