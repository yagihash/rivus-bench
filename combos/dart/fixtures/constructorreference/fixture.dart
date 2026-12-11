import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__call {
  final int n;
  Bxflow_tearoff_arg_field__call.named(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__call.named;
  final r = f(a).n;
  sink(r);
}

void flow_tearoff_arg_field__call() {
  p('fixture.dart:27:6 flow_tearoff_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_tearoff_arg_field__generic {
  final int n;
  Bxflow_tearoff_arg_field__generic.named(this.n);
}

void flow_tearoff_arg_field__generic() {
  p('fixture.dart:38:6 flow_tearoff_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__generic.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field__file {
  final int n;
  Bxflow_tearoff_arg_field__file.named(this.n);
}

void flow_tearoff_arg_field__file() {
  p('fixture.dart:59:6 flow_tearoff_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_tearoff_arg_field__pkg() {
  p('fixture.dart:65:6 flow_tearoff_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_tearoff_arg_field__closure {
  final int n;
  Bxflow_tearoff_arg_field__closure.named(this.n);
}

void flow_tearoff_arg_field__closure() {
  p('fixture.dart:76:6 flow_tearoff_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__closure.named;
    final r = f(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxflow_tearoff_arg_field__iface {
  final int n;
  Bxflow_tearoff_arg_field__iface.named(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__iface.named;
    final r = f(a).n;
    sink(r);
  }
}

void flow_tearoff_arg_field__iface() {
  p('fixture.dart:110:6 flow_tearoff_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_tearoff_arg_field__field {
  final int n;
  Bxflow_tearoff_arg_field__field.named(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_tearoff_arg_field__field() {
  p('fixture.dart:126:6 flow_tearoff_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__field.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field__elem {
  final int n;
  Bxflow_tearoff_arg_field__elem.named(this.n);
}

void flow_tearoff_arg_field__elem() {
  p('fixture.dart:144:6 flow_tearoff_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__elem.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call.named(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__call.named;
  final r = f(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic.named(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:187:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__generic.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__file {
  final int n;
  Bxctrl_1__file.named(this.n);
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:208:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure.named(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__closure.named;
    final r = f(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface.named(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__iface.named;
    final r = f(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field.named(this.n);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:269:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__field.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem.named(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__elem.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field_string__call {
  final String n;
  Bxflow_tearoff_arg_field_string__call.named(this.n);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:304:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__call.named;
  final r = f(a).n;
  sinkString(r);
}

void flow_tearoff_arg_field_string__call() {
  p('fixture.dart:313:6 flow_tearoff_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Bxflow_tearoff_arg_field_string__generic {
  final String n;
  Bxflow_tearoff_arg_field_string__generic.named(this.n);
}

void flow_tearoff_arg_field_string__generic() {
  p('fixture.dart:324:6 flow_tearoff_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:330:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__generic.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxflow_tearoff_arg_field_string__file {
  final String n;
  Bxflow_tearoff_arg_field_string__file.named(this.n);
}

void flow_tearoff_arg_field_string__file() {
  p('fixture.dart:345:6 flow_tearoff_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_tearoff_arg_field_string__pkg() {
  p('fixture.dart:351:6 flow_tearoff_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Bxflow_tearoff_arg_field_string__closure {
  final String n;
  Bxflow_tearoff_arg_field_string__closure.named(this.n);
}

void flow_tearoff_arg_field_string__closure() {
  p('fixture.dart:362:6 flow_tearoff_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:365:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final f = Bxflow_tearoff_arg_field_string__closure.named;
    final r = f(a).n;
    sinkString(r);
  };
  ctxCl();
}

class Bxflow_tearoff_arg_field_string__iface {
  final String n;
  Bxflow_tearoff_arg_field_string__iface.named(this.n);
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:386:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final f = Bxflow_tearoff_arg_field_string__iface.named;
    final r = f(a).n;
    sinkString(r);
  }
}

void flow_tearoff_arg_field_string__iface() {
  p('fixture.dart:396:6 flow_tearoff_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Bxflow_tearoff_arg_field_string__field {
  final String n;
  Bxflow_tearoff_arg_field_string__field.named(this.n);
}

class CtxBoxSE {
  String f = "";
}

void flow_tearoff_arg_field_string__field() {
  p('fixture.dart:412:6 flow_tearoff_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__field.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxflow_tearoff_arg_field_string__elem {
  final String n;
  Bxflow_tearoff_arg_field_string__elem.named(this.n);
}

void flow_tearoff_arg_field_string__elem() {
  p('fixture.dart:430:6 flow_tearoff_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__elem.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_2__call {
  final String n;
  Bxctrl_2__call.named(this.n);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:447:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__call.named;
  final r = f(a).n;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:456:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Bxctrl_2__generic {
  final String n;
  Bxctrl_2__generic.named(this.n);
}

void ctrl_2__generic() {
  p('fixture.dart:467:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:473:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__generic.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_2__file {
  final String n;
  Bxctrl_2__file.named(this.n);
}

void ctrl_2__file() {
  p('fixture.dart:488:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:494:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Bxctrl_2__closure {
  final String n;
  Bxctrl_2__closure.named(this.n);
}

void ctrl_2__closure() {
  p('fixture.dart:505:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:508:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final f = Bxctrl_2__closure.named;
    final r = f(a).n;
    sinkString(r);
  };
  ctxCl();
}

class Bxctrl_2__iface {
  final String n;
  Bxctrl_2__iface.named(this.n);
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:529:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final f = Bxctrl_2__iface.named;
    final r = f(a).n;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:539:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Bxctrl_2__field {
  final String n;
  Bxctrl_2__field.named(this.n);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:555:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__field.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_2__elem {
  final String n;
  Bxctrl_2__elem.named(this.n);
}

void ctrl_2__elem() {
  p('fixture.dart:573:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__elem.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxflow_tearoff_arg_field__mixin {
  final int n;
  Bxflow_tearoff_arg_field__mixin.named(this.n);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__mixin.named;
    final r = f(a).n;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_tearoff_arg_field__mixin() {
  p('fixture.dart:603:6 flow_tearoff_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Bxctrl_1__mixin {
  final int n;
  Bxctrl_1__mixin.named(this.n);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:616:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__mixin.named;
    final r = f(a).n;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:628:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Bxflow_tearoff_arg_field_string__mixin {
  final String n;
  Bxflow_tearoff_arg_field_string__mixin.named(this.n);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:641:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final f = Bxflow_tearoff_arg_field_string__mixin.named;
    final r = f(a).n;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_tearoff_arg_field_string__mixin() {
  p('fixture.dart:653:6 flow_tearoff_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Bxctrl_2__mixin {
  final String n;
  Bxctrl_2__mixin.named(this.n);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:666:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final f = Bxctrl_2__mixin.named;
    final r = f(a).n;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:678:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__call': flow_tearoff_arg_field__call, 'flow_tearoff_arg_field__generic': flow_tearoff_arg_field__generic, 'flow_tearoff_arg_field__file': flow_tearoff_arg_field__file, 'flow_tearoff_arg_field__pkg': flow_tearoff_arg_field__pkg, 'flow_tearoff_arg_field__closure': flow_tearoff_arg_field__closure, 'flow_tearoff_arg_field__iface': flow_tearoff_arg_field__iface, 'flow_tearoff_arg_field__field': flow_tearoff_arg_field__field, 'flow_tearoff_arg_field__elem': flow_tearoff_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_tearoff_arg_field_string__call': flow_tearoff_arg_field_string__call, 'flow_tearoff_arg_field_string__generic': flow_tearoff_arg_field_string__generic, 'flow_tearoff_arg_field_string__file': flow_tearoff_arg_field_string__file, 'flow_tearoff_arg_field_string__pkg': flow_tearoff_arg_field_string__pkg, 'flow_tearoff_arg_field_string__closure': flow_tearoff_arg_field_string__closure, 'flow_tearoff_arg_field_string__iface': flow_tearoff_arg_field_string__iface, 'flow_tearoff_arg_field_string__field': flow_tearoff_arg_field_string__field, 'flow_tearoff_arg_field_string__elem': flow_tearoff_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_tearoff_arg_field__mixin': flow_tearoff_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_tearoff_arg_field_string__mixin': flow_tearoff_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
