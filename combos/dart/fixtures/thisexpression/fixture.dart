import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__call {
  int v = 0;
  Cellflow_this_field_chain__call put(int x) {
    p('fixture.dart:15:35 Cellflow_this_field_chain__call.put');
    this.v = x;
    return this;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__call();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

void flow_this_field_chain__call() {
  p('fixture.dart:32:6 flow_this_field_chain__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Cellflow_this_field_chain__generic {
  int v = 0;
  Cellflow_this_field_chain__generic put(int x) {
    p('fixture.dart:40:38 Cellflow_this_field_chain__generic.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__generic() {
  p('fixture.dart:47:6 flow_this_field_chain__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__generic();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain__file {
  int v = 0;
  Cellflow_this_field_chain__file put(int x) {
    p('fixture.dart:66:35 Cellflow_this_field_chain__file.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__file() {
  p('fixture.dart:73:6 flow_this_field_chain__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_this_field_chain__pkg() {
  p('fixture.dart:79:6 flow_this_field_chain__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Cellflow_this_field_chain__closure {
  int v = 0;
  Cellflow_this_field_chain__closure put(int x) {
    p('fixture.dart:87:38 Cellflow_this_field_chain__closure.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__closure() {
  p('fixture.dart:94:6 flow_this_field_chain__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__closure();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  };
  ctxCl();
}

class Cellflow_this_field_chain__iface {
  int v = 0;
  Cellflow_this_field_chain__iface put(int x) {
    p('fixture.dart:111:36 Cellflow_this_field_chain__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:123:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__iface();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

void flow_this_field_chain__iface() {
  p('fixture.dart:134:6 flow_this_field_chain__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Cellflow_this_field_chain__field {
  int v = 0;
  Cellflow_this_field_chain__field put(int x) {
    p('fixture.dart:143:36 Cellflow_this_field_chain__field.put');
    this.v = x;
    return this;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_this_field_chain__field() {
  p('fixture.dart:154:6 flow_this_field_chain__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__field();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain__elem {
  int v = 0;
  Cellflow_this_field_chain__elem put(int x) {
    p('fixture.dart:170:35 Cellflow_this_field_chain__elem.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__elem() {
  p('fixture.dart:177:6 flow_this_field_chain__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__elem();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_1__call {
  int v = 0;
  Cellctrl_1__call put(int x) {
    p('fixture.dart:192:20 Cellctrl_1__call.put');
    this.v = x;
    return this;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:199:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__call();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:209:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Cellctrl_1__generic {
  int v = 0;
  Cellctrl_1__generic put(int x) {
    p('fixture.dart:217:23 Cellctrl_1__generic.put');
    this.v = x;
    return this;
  }
}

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
  final c = Cellctrl_1__generic();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_1__file {
  int v = 0;
  Cellctrl_1__file put(int x) {
    p('fixture.dart:243:20 Cellctrl_1__file.put');
    this.v = x;
    return this;
  }
}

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

class Cellctrl_1__closure {
  int v = 0;
  Cellctrl_1__closure put(int x) {
    p('fixture.dart:264:23 Cellctrl_1__closure.put');
    this.v = x;
    return this;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:271:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:274:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__closure();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  };
  ctxCl();
}

class Cellctrl_1__iface {
  int v = 0;
  Cellctrl_1__iface put(int x) {
    p('fixture.dart:288:21 Cellctrl_1__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:300:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__iface();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:311:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Cellctrl_1__field {
  int v = 0;
  Cellctrl_1__field put(int x) {
    p('fixture.dart:320:21 Cellctrl_1__field.put');
    this.v = x;
    return this;
  }
}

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
  final c = Cellctrl_1__field();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_1__elem {
  int v = 0;
  Cellctrl_1__elem put(int x) {
    p('fixture.dart:347:20 Cellctrl_1__elem.put');
    this.v = x;
    return this;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:354:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__elem();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain_string__call {
  String v = "";
  Cellflow_this_field_chain_string__call put(String x) {
    p('fixture.dart:369:42 Cellflow_this_field_chain_string__call.put');
    this.v = x;
    return this;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:376:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__call();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

void flow_this_field_chain_string__call() {
  p('fixture.dart:386:6 flow_this_field_chain_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Cellflow_this_field_chain_string__generic {
  String v = "";
  Cellflow_this_field_chain_string__generic put(String x) {
    p('fixture.dart:394:45 Cellflow_this_field_chain_string__generic.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain_string__generic() {
  p('fixture.dart:401:6 flow_this_field_chain_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:407:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__generic();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellflow_this_field_chain_string__file {
  String v = "";
  Cellflow_this_field_chain_string__file put(String x) {
    p('fixture.dart:420:42 Cellflow_this_field_chain_string__file.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain_string__file() {
  p('fixture.dart:427:6 flow_this_field_chain_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_this_field_chain_string__pkg() {
  p('fixture.dart:433:6 flow_this_field_chain_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Cellflow_this_field_chain_string__closure {
  String v = "";
  Cellflow_this_field_chain_string__closure put(String x) {
    p('fixture.dart:441:45 Cellflow_this_field_chain_string__closure.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain_string__closure() {
  p('fixture.dart:448:6 flow_this_field_chain_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:451:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__closure();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  };
  ctxCl();
}

class Cellflow_this_field_chain_string__iface {
  String v = "";
  Cellflow_this_field_chain_string__iface put(String x) {
    p('fixture.dart:465:43 Cellflow_this_field_chain_string__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:477:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__iface();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

void flow_this_field_chain_string__iface() {
  p('fixture.dart:488:6 flow_this_field_chain_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Cellflow_this_field_chain_string__field {
  String v = "";
  Cellflow_this_field_chain_string__field put(String x) {
    p('fixture.dart:497:43 Cellflow_this_field_chain_string__field.put');
    this.v = x;
    return this;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_this_field_chain_string__field() {
  p('fixture.dart:508:6 flow_this_field_chain_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__field();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellflow_this_field_chain_string__elem {
  String v = "";
  Cellflow_this_field_chain_string__elem put(String x) {
    p('fixture.dart:524:42 Cellflow_this_field_chain_string__elem.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain_string__elem() {
  p('fixture.dart:531:6 flow_this_field_chain_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__elem();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_2__call {
  String v = "";
  Cellctrl_2__call put(String x) {
    p('fixture.dart:546:20 Cellctrl_2__call.put');
    this.v = x;
    return this;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:553:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__call();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:563:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Cellctrl_2__generic {
  String v = "";
  Cellctrl_2__generic put(String x) {
    p('fixture.dart:571:23 Cellctrl_2__generic.put');
    this.v = x;
    return this;
  }
}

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
  final c = Cellctrl_2__generic();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_2__file {
  String v = "";
  Cellctrl_2__file put(String x) {
    p('fixture.dart:597:20 Cellctrl_2__file.put');
    this.v = x;
    return this;
  }
}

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

class Cellctrl_2__closure {
  String v = "";
  Cellctrl_2__closure put(String x) {
    p('fixture.dart:618:23 Cellctrl_2__closure.put');
    this.v = x;
    return this;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:625:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:628:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__closure();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  };
  ctxCl();
}

class Cellctrl_2__iface {
  String v = "";
  Cellctrl_2__iface put(String x) {
    p('fixture.dart:642:21 Cellctrl_2__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:654:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__iface();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:665:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Cellctrl_2__field {
  String v = "";
  Cellctrl_2__field put(String x) {
    p('fixture.dart:674:21 Cellctrl_2__field.put');
    this.v = x;
    return this;
  }
}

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
  final c = Cellctrl_2__field();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_2__elem {
  String v = "";
  Cellctrl_2__elem put(String x) {
    p('fixture.dart:701:20 Cellctrl_2__elem.put');
    this.v = x;
    return this;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:708:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__elem();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellflow_this_field_chain__mixin {
  int v = 0;
  Cellflow_this_field_chain__mixin put(int x) {
    p('fixture.dart:723:36 Cellflow_this_field_chain__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:731:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__mixin();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_this_field_chain__mixin() {
  p('fixture.dart:744:6 flow_this_field_chain__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Cellctrl_1__mixin {
  int v = 0;
  Cellctrl_1__mixin put(int x) {
    p('fixture.dart:753:21 Cellctrl_1__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:761:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__mixin();
    final d1 = c.put(a);
    final r = d1.v;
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

class Cellflow_this_field_chain_string__mixin {
  String v = "";
  Cellflow_this_field_chain_string__mixin put(String x) {
    p('fixture.dart:783:43 Cellflow_this_field_chain_string__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:791:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__mixin();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_this_field_chain_string__mixin() {
  p('fixture.dart:804:6 flow_this_field_chain_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Cellctrl_2__mixin {
  String v = "";
  Cellctrl_2__mixin put(String x) {
    p('fixture.dart:813:21 Cellctrl_2__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:821:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__mixin();
    final d1 = c.put(a);
    final r = d1.v;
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

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__call': flow_this_field_chain__call, 'flow_this_field_chain__generic': flow_this_field_chain__generic, 'flow_this_field_chain__file': flow_this_field_chain__file, 'flow_this_field_chain__pkg': flow_this_field_chain__pkg, 'flow_this_field_chain__closure': flow_this_field_chain__closure, 'flow_this_field_chain__iface': flow_this_field_chain__iface, 'flow_this_field_chain__field': flow_this_field_chain__field, 'flow_this_field_chain__elem': flow_this_field_chain__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_this_field_chain_string__call': flow_this_field_chain_string__call, 'flow_this_field_chain_string__generic': flow_this_field_chain_string__generic, 'flow_this_field_chain_string__file': flow_this_field_chain_string__file, 'flow_this_field_chain_string__pkg': flow_this_field_chain_string__pkg, 'flow_this_field_chain_string__closure': flow_this_field_chain_string__closure, 'flow_this_field_chain_string__iface': flow_this_field_chain_string__iface, 'flow_this_field_chain_string__field': flow_this_field_chain_string__field, 'flow_this_field_chain_string__elem': flow_this_field_chain_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_this_field_chain__mixin': flow_this_field_chain__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_this_field_chain_string__mixin': flow_this_field_chain_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
