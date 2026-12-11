import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_patfield_second__call {
  final int first;
  final int second;
  const Pairflow_patfield_second__call(this.first, this.second);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__call(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__call(second: var v)) {
    sink(v);
  }
}

void flow_patfield_second__call() {
  p('fixture.dart:30:6 flow_patfield_second__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Pairflow_patfield_second__generic {
  final int first;
  final int second;
  const Pairflow_patfield_second__generic(this.first, this.second);
}

void flow_patfield_second__generic() {
  p('fixture.dart:42:6 flow_patfield_second__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__generic(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__generic(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second__file {
  final int first;
  final int second;
  const Pairflow_patfield_second__file(this.first, this.second);
}

void flow_patfield_second__file() {
  p('fixture.dart:66:6 flow_patfield_second__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_patfield_second__pkg() {
  p('fixture.dart:72:6 flow_patfield_second__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Pairflow_patfield_second__closure {
  final int first;
  final int second;
  const Pairflow_patfield_second__closure(this.first, this.second);
}

void flow_patfield_second__closure() {
  p('fixture.dart:84:6 flow_patfield_second__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__closure(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__closure(second: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

class Pairflow_patfield_second__iface {
  final int first;
  final int second;
  const Pairflow_patfield_second__iface(this.first, this.second);
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:111:8 CtxImplI.run');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__iface(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__iface(second: var v)) {
      sink(v);
    }
  }
}

void flow_patfield_second__iface() {
  p('fixture.dart:123:6 flow_patfield_second__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Pairflow_patfield_second__field {
  final int first;
  final int second;
  const Pairflow_patfield_second__field(this.first, this.second);
}

class CtxBoxI {
  int f = 0;
}

void flow_patfield_second__field() {
  p('fixture.dart:140:6 flow_patfield_second__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__field(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__field(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second__elem {
  final int first;
  final int second;
  const Pairflow_patfield_second__elem(this.first, this.second);
}

void flow_patfield_second__elem() {
  p('fixture.dart:161:6 flow_patfield_second__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__elem(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__elem(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__call {
  final int first;
  final int second;
  const Pairctrl_1__call(this.first, this.second);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:181:6 ctxCallC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__call(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__call(second: var v)) {
    sink(v);
  }
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Pairctrl_1__generic {
  final int first;
  final int second;
  const Pairctrl_1__generic(this.first, this.second);
}

void ctrl_1__generic() {
  p('fixture.dart:204:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:210:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__generic(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__generic(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__file {
  final int first;
  final int second;
  const Pairctrl_1__file(this.first, this.second);
}

void ctrl_1__file() {
  p('fixture.dart:228:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:234:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Pairctrl_1__closure {
  final int first;
  final int second;
  const Pairctrl_1__closure(this.first, this.second);
}

void ctrl_1__closure() {
  p('fixture.dart:246:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:249:17 func-lit');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__closure(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__closure(second: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

class Pairctrl_1__iface {
  final int first;
  final int second;
  const Pairctrl_1__iface(this.first, this.second);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:273:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__iface(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__iface(second: var v)) {
      sink(v);
    }
  }
}

void ctrl_1__iface() {
  p('fixture.dart:285:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Pairctrl_1__field {
  final int first;
  final int second;
  const Pairctrl_1__field(this.first, this.second);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:302:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__field(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__field(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__elem {
  final int first;
  final int second;
  const Pairctrl_1__elem(this.first, this.second);
}

void ctrl_1__elem() {
  p('fixture.dart:323:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__elem(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__elem(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second_string__call {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__call(this.first, this.second);
}

void ctxCallSI(String ctxSrc) {
  p('fixture.dart:343:6 ctxCallSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__call(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__call(second: var v)) {
    sinkString(v);
  }
}

void flow_patfield_second_string__call() {
  p('fixture.dart:354:6 flow_patfield_second_string__call');
  final ctxS = sourceString();
  ctxCallSI(ctxS);
}

class Pairflow_patfield_second_string__generic {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__generic(this.first, this.second);
}

void flow_patfield_second_string__generic() {
  p('fixture.dart:366:6 flow_patfield_second_string__generic');
  final ctxS = sourceString();
  ctxGenSI(ctxS);
}

void ctxGenSI<T extends String>(T ctxP) {
  p('fixture.dart:372:6 ctxGenSI');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__generic(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__generic(second: var v)) {
    sinkString(v);
  }
}

class Pairflow_patfield_second_string__file {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__file(this.first, this.second);
}

void flow_patfield_second_string__file() {
  p('fixture.dart:390:6 flow_patfield_second_string__file');
  final ctxS = sourceString();
  ctxFileSI(ctxS);
}

void flow_patfield_second_string__pkg() {
  p('fixture.dart:396:6 flow_patfield_second_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSI(ctxS);
}

class Pairflow_patfield_second_string__closure {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__closure(this.first, this.second);
}

void flow_patfield_second_string__closure() {
  p('fixture.dart:408:6 flow_patfield_second_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:411:17 func-lit');
    final a = "c10";
    final b = ctxSrc;
    final pr = Pairflow_patfield_second_string__closure(a, b);
    final u = "c30";
    if (pr case Pairflow_patfield_second_string__closure(second: var v)) {
      sinkString(v);
    }
  };
  ctxCl();
}

class Pairflow_patfield_second_string__iface {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__iface(this.first, this.second);
}

abstract class CtxRunnerSI {
  void run(String src);
}

class CtxImplSI implements CtxRunnerSI {
  void run(String ctxSrc) {
    p('fixture.dart:435:8 CtxImplSI.run');
    final a = "c10";
    final b = ctxSrc;
    final pr = Pairflow_patfield_second_string__iface(a, b);
    final u = "c30";
    if (pr case Pairflow_patfield_second_string__iface(second: var v)) {
      sinkString(v);
    }
  }
}

void flow_patfield_second_string__iface() {
  p('fixture.dart:447:6 flow_patfield_second_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSI ctxR = CtxImplSI();
  ctxR.run(ctxS);
}

class Pairflow_patfield_second_string__field {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__field(this.first, this.second);
}

class CtxBoxSI {
  String f = "";
}

void flow_patfield_second_string__field() {
  p('fixture.dart:464:6 flow_patfield_second_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__field(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__field(second: var v)) {
    sinkString(v);
  }
}

class Pairflow_patfield_second_string__elem {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__elem(this.first, this.second);
}

void flow_patfield_second_string__elem() {
  p('fixture.dart:485:6 flow_patfield_second_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__elem(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__elem(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_2__call {
  final String first;
  final String second;
  const Pairctrl_2__call(this.first, this.second);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:505:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__call(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__call(second: var v)) {
    sinkString(v);
  }
}

void ctrl_2__call() {
  p('fixture.dart:516:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Pairctrl_2__generic {
  final String first;
  final String second;
  const Pairctrl_2__generic(this.first, this.second);
}

void ctrl_2__generic() {
  p('fixture.dart:528:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:534:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__generic(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__generic(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_2__file {
  final String first;
  final String second;
  const Pairctrl_2__file(this.first, this.second);
}

void ctrl_2__file() {
  p('fixture.dart:552:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:558:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Pairctrl_2__closure {
  final String first;
  final String second;
  const Pairctrl_2__closure(this.first, this.second);
}

void ctrl_2__closure() {
  p('fixture.dart:570:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:573:17 func-lit');
    final a = "c10";
    final b = "c20";
    final pr = Pairctrl_2__closure(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_2__closure(second: var v)) {
      sinkString(v);
    }
  };
  ctxCl();
}

class Pairctrl_2__iface {
  final String first;
  final String second;
  const Pairctrl_2__iface(this.first, this.second);
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:597:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final pr = Pairctrl_2__iface(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_2__iface(second: var v)) {
      sinkString(v);
    }
  }
}

void ctrl_2__iface() {
  p('fixture.dart:609:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Pairctrl_2__field {
  final String first;
  final String second;
  const Pairctrl_2__field(this.first, this.second);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:626:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__field(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__field(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_2__elem {
  final String first;
  final String second;
  const Pairctrl_2__elem(this.first, this.second);
}

void ctrl_2__elem() {
  p('fixture.dart:647:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__elem(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__elem(second: var v)) {
    sinkString(v);
  }
}

class Pairflow_patfield_second__mixin {
  final int first;
  final int second;
  const Pairflow_patfield_second__mixin(this.first, this.second);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:668:8 CtxMixinI.run');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__mixin(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__mixin(second: var v)) {
      sink(v);
    }
  }
}

class CtxHostI with CtxMixinI {}

void flow_patfield_second__mixin() {
  p('fixture.dart:682:6 flow_patfield_second__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Pairctrl_1__mixin {
  final int first;
  final int second;
  const Pairctrl_1__mixin(this.first, this.second);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:696:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__mixin(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__mixin(second: var v)) {
      sink(v);
    }
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:710:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Pairflow_patfield_second_string__mixin {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__mixin(this.first, this.second);
}

mixin CtxMixinSI {
  void run(String ctxSrc) {
    p('fixture.dart:724:8 CtxMixinSI.run');
    final a = "c10";
    final b = ctxSrc;
    final pr = Pairflow_patfield_second_string__mixin(a, b);
    final u = "c30";
    if (pr case Pairflow_patfield_second_string__mixin(second: var v)) {
      sinkString(v);
    }
  }
}

class CtxHostSI with CtxMixinSI {}

void flow_patfield_second_string__mixin() {
  p('fixture.dart:738:6 flow_patfield_second_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSI();
  ctxH.run(ctxS);
}

class Pairctrl_2__mixin {
  final String first;
  final String second;
  const Pairctrl_2__mixin(this.first, this.second);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:752:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final pr = Pairctrl_2__mixin(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_2__mixin(second: var v)) {
      sinkString(v);
    }
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:766:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__call': flow_patfield_second__call, 'flow_patfield_second__generic': flow_patfield_second__generic, 'flow_patfield_second__file': flow_patfield_second__file, 'flow_patfield_second__pkg': flow_patfield_second__pkg, 'flow_patfield_second__closure': flow_patfield_second__closure, 'flow_patfield_second__iface': flow_patfield_second__iface, 'flow_patfield_second__field': flow_patfield_second__field, 'flow_patfield_second__elem': flow_patfield_second__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_patfield_second_string__call': flow_patfield_second_string__call, 'flow_patfield_second_string__generic': flow_patfield_second_string__generic, 'flow_patfield_second_string__file': flow_patfield_second_string__file, 'flow_patfield_second_string__pkg': flow_patfield_second_string__pkg, 'flow_patfield_second_string__closure': flow_patfield_second_string__closure, 'flow_patfield_second_string__iface': flow_patfield_second_string__iface, 'flow_patfield_second_string__field': flow_patfield_second_string__field, 'flow_patfield_second_string__elem': flow_patfield_second_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_patfield_second__mixin': flow_patfield_second__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_patfield_second_string__mixin': flow_patfield_second_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
