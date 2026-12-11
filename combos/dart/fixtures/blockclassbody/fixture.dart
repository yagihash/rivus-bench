import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read__call {
  int s = 0;
  int take() {
    p('fixture.dart:15:7 Slotflow_body_field_write_read__call.take');
    return s;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void flow_body_field_write_read__call() {
  p('fixture.dart:31:6 flow_body_field_write_read__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Slotflow_body_field_write_read__generic {
  int s = 0;
  int take() {
    p('fixture.dart:39:7 Slotflow_body_field_write_read__generic.take');
    return s;
  }
}

void flow_body_field_write_read__generic() {
  p('fixture.dart:45:6 flow_body_field_write_read__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read__file {
  int s = 0;
  int take() {
    p('fixture.dart:64:7 Slotflow_body_field_write_read__file.take');
    return s;
  }
}

void flow_body_field_write_read__file() {
  p('fixture.dart:70:6 flow_body_field_write_read__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_body_field_write_read__pkg() {
  p('fixture.dart:76:6 flow_body_field_write_read__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Slotflow_body_field_write_read__closure {
  int s = 0;
  int take() {
    p('fixture.dart:84:7 Slotflow_body_field_write_read__closure.take');
    return s;
  }
}

void flow_body_field_write_read__closure() {
  p('fixture.dart:90:6 flow_body_field_write_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Slotflow_body_field_write_read__iface {
  int s = 0;
  int take() {
    p('fixture.dart:107:7 Slotflow_body_field_write_read__iface.take');
    return s;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:118:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void flow_body_field_write_read__iface() {
  p('fixture.dart:129:6 flow_body_field_write_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Slotflow_body_field_write_read__field {
  int s = 0;
  int take() {
    p('fixture.dart:138:7 Slotflow_body_field_write_read__field.take');
    return s;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_body_field_write_read__field() {
  p('fixture.dart:148:6 flow_body_field_write_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read__elem {
  int s = 0;
  int take() {
    p('fixture.dart:164:7 Slotflow_body_field_write_read__elem.take');
    return s;
  }
}

void flow_body_field_write_read__elem() {
  p('fixture.dart:170:6 flow_body_field_write_read__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:185:7 Slotctrl_1__call.take');
    return s;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:191:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:201:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Slotctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:209:7 Slotctrl_1__generic.take');
    return s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:215:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:221:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__file {
  int s = 0;
  int take() {
    p('fixture.dart:234:7 Slotctrl_1__file.take');
    return s;
  }
}

void ctrl_1__file() {
  p('fixture.dart:240:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:246:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Slotctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:254:7 Slotctrl_1__closure.take');
    return s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:260:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:263:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Slotctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:277:7 Slotctrl_1__iface.take');
    return s;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:288:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:299:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Slotctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:308:7 Slotctrl_1__field.take');
    return s;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:318:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:334:7 Slotctrl_1__elem.take');
    return s;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:340:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read_string__call {
  String s = "";
  String take() {
    p('fixture.dart:355:10 Slotflow_body_field_write_read_string__call.take');
    return s;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:361:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__call();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

void flow_body_field_write_read_string__call() {
  p('fixture.dart:371:6 flow_body_field_write_read_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Slotflow_body_field_write_read_string__generic {
  String s = "";
  String take() {
    p('fixture.dart:379:10 Slotflow_body_field_write_read_string__generic.take');
    return s;
  }
}

void flow_body_field_write_read_string__generic() {
  p('fixture.dart:385:6 flow_body_field_write_read_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:391:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__generic();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotflow_body_field_write_read_string__file {
  String s = "";
  String take() {
    p('fixture.dart:404:10 Slotflow_body_field_write_read_string__file.take');
    return s;
  }
}

void flow_body_field_write_read_string__file() {
  p('fixture.dart:410:6 flow_body_field_write_read_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_body_field_write_read_string__pkg() {
  p('fixture.dart:416:6 flow_body_field_write_read_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Slotflow_body_field_write_read_string__closure {
  String s = "";
  String take() {
    p('fixture.dart:424:10 Slotflow_body_field_write_read_string__closure.take');
    return s;
  }
}

void flow_body_field_write_read_string__closure() {
  p('fixture.dart:430:6 flow_body_field_write_read_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:433:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final o = Slotflow_body_field_write_read_string__closure();
    o.s = a;
    final r = o.take();
    sinkString(r);
  };
  ctxCl();
}

class Slotflow_body_field_write_read_string__iface {
  String s = "";
  String take() {
    p('fixture.dart:447:10 Slotflow_body_field_write_read_string__iface.take');
    return s;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:458:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Slotflow_body_field_write_read_string__iface();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

void flow_body_field_write_read_string__iface() {
  p('fixture.dart:469:6 flow_body_field_write_read_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Slotflow_body_field_write_read_string__field {
  String s = "";
  String take() {
    p('fixture.dart:478:10 Slotflow_body_field_write_read_string__field.take');
    return s;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_body_field_write_read_string__field() {
  p('fixture.dart:488:6 flow_body_field_write_read_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__field();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotflow_body_field_write_read_string__elem {
  String s = "";
  String take() {
    p('fixture.dart:504:10 Slotflow_body_field_write_read_string__elem.take');
    return s;
  }
}

void flow_body_field_write_read_string__elem() {
  p('fixture.dart:510:6 flow_body_field_write_read_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__elem();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotctrl_2__call {
  String s = "";
  String take() {
    p('fixture.dart:525:10 Slotctrl_2__call.take');
    return s;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:531:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__call();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:541:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Slotctrl_2__generic {
  String s = "";
  String take() {
    p('fixture.dart:549:10 Slotctrl_2__generic.take');
    return s;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:555:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:561:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__generic();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotctrl_2__file {
  String s = "";
  String take() {
    p('fixture.dart:574:10 Slotctrl_2__file.take');
    return s;
  }
}

void ctrl_2__file() {
  p('fixture.dart:580:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:586:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Slotctrl_2__closure {
  String s = "";
  String take() {
    p('fixture.dart:594:10 Slotctrl_2__closure.take');
    return s;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:600:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:603:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final o = Slotctrl_2__closure();
    o.s = a;
    final r = o.take();
    sinkString(r);
  };
  ctxCl();
}

class Slotctrl_2__iface {
  String s = "";
  String take() {
    p('fixture.dart:617:10 Slotctrl_2__iface.take');
    return s;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:628:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Slotctrl_2__iface();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:639:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Slotctrl_2__field {
  String s = "";
  String take() {
    p('fixture.dart:648:10 Slotctrl_2__field.take');
    return s;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:658:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__field();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotctrl_2__elem {
  String s = "";
  String take() {
    p('fixture.dart:674:10 Slotctrl_2__elem.take');
    return s;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:680:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__elem();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotflow_body_field_write_read__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:695:7 Slotflow_body_field_write_read__mixin.take');
    return s;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:702:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__mixin();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_body_field_write_read__mixin() {
  p('fixture.dart:715:6 flow_body_field_write_read__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Slotctrl_1__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:724:7 Slotctrl_1__mixin.take');
    return s;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:731:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__mixin();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:744:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Slotflow_body_field_write_read_string__mixin {
  String s = "";
  String take() {
    p('fixture.dart:753:10 Slotflow_body_field_write_read_string__mixin.take');
    return s;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:760:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Slotflow_body_field_write_read_string__mixin();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_body_field_write_read_string__mixin() {
  p('fixture.dart:773:6 flow_body_field_write_read_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Slotctrl_2__mixin {
  String s = "";
  String take() {
    p('fixture.dart:782:10 Slotctrl_2__mixin.take');
    return s;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:789:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Slotctrl_2__mixin();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:802:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__call': flow_body_field_write_read__call, 'flow_body_field_write_read__generic': flow_body_field_write_read__generic, 'flow_body_field_write_read__file': flow_body_field_write_read__file, 'flow_body_field_write_read__pkg': flow_body_field_write_read__pkg, 'flow_body_field_write_read__closure': flow_body_field_write_read__closure, 'flow_body_field_write_read__iface': flow_body_field_write_read__iface, 'flow_body_field_write_read__field': flow_body_field_write_read__field, 'flow_body_field_write_read__elem': flow_body_field_write_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_body_field_write_read_string__call': flow_body_field_write_read_string__call, 'flow_body_field_write_read_string__generic': flow_body_field_write_read_string__generic, 'flow_body_field_write_read_string__file': flow_body_field_write_read_string__file, 'flow_body_field_write_read_string__pkg': flow_body_field_write_read_string__pkg, 'flow_body_field_write_read_string__closure': flow_body_field_write_read_string__closure, 'flow_body_field_write_read_string__iface': flow_body_field_write_read_string__iface, 'flow_body_field_write_read_string__field': flow_body_field_write_read_string__field, 'flow_body_field_write_read_string__elem': flow_body_field_write_read_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_body_field_write_read__mixin': flow_body_field_write_read__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_body_field_write_read_string__mixin': flow_body_field_write_read_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
