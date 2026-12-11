import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__call {
  final int n;
  Tagflow_to_string__call(this.n);
  @override
  String toString() {
    p('fixture.dart:17:10 Tagflow_to_string__call.toString');
    return 'tag$n';
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

void flow_to_string__call() {
  p('fixture.dart:34:6 flow_to_string__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Tagflow_to_string__generic {
  final int n;
  Tagflow_to_string__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:44:10 Tagflow_to_string__generic.toString');
    return 'tag$n';
  }
}

void flow_to_string__generic() {
  p('fixture.dart:50:6 flow_to_string__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:56:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string__file {
  final int n;
  Tagflow_to_string__file(this.n);
  @override
  String toString() {
    p('fixture.dart:72:10 Tagflow_to_string__file.toString');
    return 'tag$n';
  }
}

void flow_to_string__file() {
  p('fixture.dart:78:6 flow_to_string__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_to_string__pkg() {
  p('fixture.dart:84:6 flow_to_string__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Tagflow_to_string__closure {
  final int n;
  Tagflow_to_string__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:94:10 Tagflow_to_string__closure.toString');
    return 'tag$n';
  }
}

void flow_to_string__closure() {
  p('fixture.dart:100:6 flow_to_string__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:103:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  };
  ctxCl();
}

class Tagflow_to_string__iface {
  final int n;
  Tagflow_to_string__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:120:10 Tagflow_to_string__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:131:8 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

void flow_to_string__iface() {
  p('fixture.dart:143:6 flow_to_string__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Tagflow_to_string__field {
  final int n;
  Tagflow_to_string__field(this.n);
  @override
  String toString() {
    p('fixture.dart:154:10 Tagflow_to_string__field.toString');
    return 'tag$n';
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_to_string__field() {
  p('fixture.dart:164:6 flow_to_string__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__field(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string__elem {
  final int n;
  Tagflow_to_string__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:183:10 Tagflow_to_string__elem.toString');
    return 'tag$n';
  }
}

void flow_to_string__elem() {
  p('fixture.dart:189:6 flow_to_string__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_1__call {
  final int n;
  Tagctrl_1__call(this.n);
  @override
  String toString() {
    p('fixture.dart:207:10 Tagctrl_1__call.toString');
    return 'tag$n';
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:213:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:224:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Tagctrl_1__generic {
  final int n;
  Tagctrl_1__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:234:10 Tagctrl_1__generic.toString');
    return 'tag$n';
  }
}

void ctrl_1__generic() {
  p('fixture.dart:240:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:246:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_1__file {
  final int n;
  Tagctrl_1__file(this.n);
  @override
  String toString() {
    p('fixture.dart:262:10 Tagctrl_1__file.toString');
    return 'tag$n';
  }
}

void ctrl_1__file() {
  p('fixture.dart:268:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:274:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Tagctrl_1__closure {
  final int n;
  Tagctrl_1__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:284:10 Tagctrl_1__closure.toString');
    return 'tag$n';
  }
}

void ctrl_1__closure() {
  p('fixture.dart:290:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:293:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  };
  ctxCl();
}

class Tagctrl_1__iface {
  final int n;
  Tagctrl_1__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:310:10 Tagctrl_1__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:321:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:333:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Tagctrl_1__field {
  final int n;
  Tagctrl_1__field(this.n);
  @override
  String toString() {
    p('fixture.dart:344:10 Tagctrl_1__field.toString');
    return 'tag$n';
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:354:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__field(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_1__elem {
  final int n;
  Tagctrl_1__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:373:10 Tagctrl_1__elem.toString');
    return 'tag$n';
  }
}

void ctrl_1__elem() {
  p('fixture.dart:379:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string_string__call {
  final String n;
  Tagflow_to_string_string__call(this.n);
  @override
  String toString() {
    p('fixture.dart:397:10 Tagflow_to_string_string__call.toString');
    return 'tag$n';
  }
}

void ctxCallSI(String ctxSrc) {
  p('fixture.dart:403:6 ctxCallSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

void flow_to_string_string__call() {
  p('fixture.dart:414:6 flow_to_string_string__call');
  final ctxS = sourceString();
  ctxCallSI(ctxS);
}

class Tagflow_to_string_string__generic {
  final String n;
  Tagflow_to_string_string__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:424:10 Tagflow_to_string_string__generic.toString');
    return 'tag$n';
  }
}

void flow_to_string_string__generic() {
  p('fixture.dart:430:6 flow_to_string_string__generic');
  final ctxS = sourceString();
  ctxGenSI(ctxS);
}

void ctxGenSI<T extends String>(T ctxP) {
  p('fixture.dart:436:6 ctxGenSI');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagflow_to_string_string__file {
  final String n;
  Tagflow_to_string_string__file(this.n);
  @override
  String toString() {
    p('fixture.dart:452:10 Tagflow_to_string_string__file.toString');
    return 'tag$n';
  }
}

void flow_to_string_string__file() {
  p('fixture.dart:458:6 flow_to_string_string__file');
  final ctxS = sourceString();
  ctxFileSI(ctxS);
}

void flow_to_string_string__pkg() {
  p('fixture.dart:464:6 flow_to_string_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSI(ctxS);
}

class Tagflow_to_string_string__closure {
  final String n;
  Tagflow_to_string_string__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:474:10 Tagflow_to_string_string__closure.toString');
    return 'tag$n';
  }
}

void flow_to_string_string__closure() {
  p('fixture.dart:480:6 flow_to_string_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:483:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final o = Tagflow_to_string_string__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  };
  ctxCl();
}

class Tagflow_to_string_string__iface {
  final String n;
  Tagflow_to_string_string__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:500:10 Tagflow_to_string_string__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerSI {
  void run(String src);
}

class CtxImplSI implements CtxRunnerSI {
  void run(String ctxSrc) {
    p('fixture.dart:511:8 CtxImplSI.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Tagflow_to_string_string__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

void flow_to_string_string__iface() {
  p('fixture.dart:523:6 flow_to_string_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSI ctxR = CtxImplSI();
  ctxR.run(ctxS);
}

class Tagflow_to_string_string__field {
  final String n;
  Tagflow_to_string_string__field(this.n);
  @override
  String toString() {
    p('fixture.dart:534:10 Tagflow_to_string_string__field.toString');
    return 'tag$n';
  }
}

class CtxBoxSI {
  String f = "";
}

void flow_to_string_string__field() {
  p('fixture.dart:544:6 flow_to_string_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__field(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagflow_to_string_string__elem {
  final String n;
  Tagflow_to_string_string__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:563:10 Tagflow_to_string_string__elem.toString');
    return 'tag$n';
  }
}

void flow_to_string_string__elem() {
  p('fixture.dart:569:6 flow_to_string_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagctrl_2__call {
  final String n;
  Tagctrl_2__call(this.n);
  @override
  String toString() {
    p('fixture.dart:587:10 Tagctrl_2__call.toString');
    return 'tag$n';
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:593:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:604:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Tagctrl_2__generic {
  final String n;
  Tagctrl_2__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:614:10 Tagctrl_2__generic.toString');
    return 'tag$n';
  }
}

void ctrl_2__generic() {
  p('fixture.dart:620:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:626:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagctrl_2__file {
  final String n;
  Tagctrl_2__file(this.n);
  @override
  String toString() {
    p('fixture.dart:642:10 Tagctrl_2__file.toString');
    return 'tag$n';
  }
}

void ctrl_2__file() {
  p('fixture.dart:648:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:654:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Tagctrl_2__closure {
  final String n;
  Tagctrl_2__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:664:10 Tagctrl_2__closure.toString');
    return 'tag$n';
  }
}

void ctrl_2__closure() {
  p('fixture.dart:670:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:673:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final o = Tagctrl_2__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  };
  ctxCl();
}

class Tagctrl_2__iface {
  final String n;
  Tagctrl_2__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:690:10 Tagctrl_2__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:701:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Tagctrl_2__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:713:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Tagctrl_2__field {
  final String n;
  Tagctrl_2__field(this.n);
  @override
  String toString() {
    p('fixture.dart:724:10 Tagctrl_2__field.toString');
    return 'tag$n';
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:734:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__field(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagctrl_2__elem {
  final String n;
  Tagctrl_2__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:753:10 Tagctrl_2__elem.toString');
    return 'tag$n';
  }
}

void ctrl_2__elem() {
  p('fixture.dart:759:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagflow_to_string__mixin {
  final int n;
  Tagflow_to_string__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:777:10 Tagflow_to_string__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:784:8 CtxMixinI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_to_string__mixin() {
  p('fixture.dart:798:6 flow_to_string__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Tagctrl_1__mixin {
  final int n;
  Tagctrl_1__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:809:10 Tagctrl_1__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:816:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:830:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Tagflow_to_string_string__mixin {
  final String n;
  Tagflow_to_string_string__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:841:10 Tagflow_to_string_string__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinSI {
  void run(String ctxSrc) {
    p('fixture.dart:848:8 CtxMixinSI.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Tagflow_to_string_string__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

class CtxHostSI with CtxMixinSI {}

void flow_to_string_string__mixin() {
  p('fixture.dart:862:6 flow_to_string_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSI();
  ctxH.run(ctxS);
}

class Tagctrl_2__mixin {
  final String n;
  Tagctrl_2__mixin(this.n);
  @override
  String toString() {
    p('fixture.dart:873:10 Tagctrl_2__mixin.toString');
    return 'tag$n';
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:880:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Tagctrl_2__mixin(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:894:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__call': flow_to_string__call, 'flow_to_string__generic': flow_to_string__generic, 'flow_to_string__file': flow_to_string__file, 'flow_to_string__pkg': flow_to_string__pkg, 'flow_to_string__closure': flow_to_string__closure, 'flow_to_string__iface': flow_to_string__iface, 'flow_to_string__field': flow_to_string__field, 'flow_to_string__elem': flow_to_string__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_to_string_string__call': flow_to_string_string__call, 'flow_to_string_string__generic': flow_to_string_string__generic, 'flow_to_string_string__file': flow_to_string_string__file, 'flow_to_string_string__pkg': flow_to_string_string__pkg, 'flow_to_string_string__closure': flow_to_string_string__closure, 'flow_to_string_string__iface': flow_to_string_string__iface, 'flow_to_string_string__field': flow_to_string_string__field, 'flow_to_string_string__elem': flow_to_string_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_to_string__mixin': flow_to_string__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_to_string_string__mixin': flow_to_string_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
