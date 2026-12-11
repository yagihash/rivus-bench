import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on__call {
  int core(int v) {
    p('fixture.dart:14:7 Boflow_mixin_on__call.core');
    return v;
  }
}

mixin Rcflow_mixin_on__call on Boflow_mixin_on__call {
  int reach(int v) {
    p('fixture.dart:21:7 Rcflow_mixin_on__call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__call extends Boflow_mixin_on__call with Rcflow_mixin_on__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:29:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__call();
  final r = h.reach(a);
  sink(r);
}

void flow_mixin_on__call() {
  p('fixture.dart:38:6 flow_mixin_on__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Boflow_mixin_on__generic {
  int core(int v) {
    p('fixture.dart:45:7 Boflow_mixin_on__generic.core');
    return v;
  }
}

mixin Rcflow_mixin_on__generic on Boflow_mixin_on__generic {
  int reach(int v) {
    p('fixture.dart:52:7 Rcflow_mixin_on__generic.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__generic extends Boflow_mixin_on__generic with Rcflow_mixin_on__generic {}

void flow_mixin_on__generic() {
  p('fixture.dart:60:6 flow_mixin_on__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__generic();
  final r = h.reach(a);
  sink(r);
}

class Boflow_mixin_on__file {
  int core(int v) {
    p('fixture.dart:77:7 Boflow_mixin_on__file.core');
    return v;
  }
}

mixin Rcflow_mixin_on__file on Boflow_mixin_on__file {
  int reach(int v) {
    p('fixture.dart:84:7 Rcflow_mixin_on__file.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__file extends Boflow_mixin_on__file with Rcflow_mixin_on__file {}

void flow_mixin_on__file() {
  p('fixture.dart:92:6 flow_mixin_on__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_on__pkg() {
  p('fixture.dart:98:6 flow_mixin_on__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Boflow_mixin_on__closure {
  int core(int v) {
    p('fixture.dart:105:7 Boflow_mixin_on__closure.core');
    return v;
  }
}

mixin Rcflow_mixin_on__closure on Boflow_mixin_on__closure {
  int reach(int v) {
    p('fixture.dart:112:7 Rcflow_mixin_on__closure.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__closure extends Boflow_mixin_on__closure with Rcflow_mixin_on__closure {}

void flow_mixin_on__closure() {
  p('fixture.dart:120:6 flow_mixin_on__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__closure();
    final r = h.reach(a);
    sink(r);
  };
  ctxCl();
}

class Boflow_mixin_on__iface {
  int core(int v) {
    p('fixture.dart:135:7 Boflow_mixin_on__iface.core');
    return v;
  }
}

mixin Rcflow_mixin_on__iface on Boflow_mixin_on__iface {
  int reach(int v) {
    p('fixture.dart:142:7 Rcflow_mixin_on__iface.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__iface extends Boflow_mixin_on__iface with Rcflow_mixin_on__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:155:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__iface();
    final r = h.reach(a);
    sink(r);
  }
}

void flow_mixin_on__iface() {
  p('fixture.dart:165:6 flow_mixin_on__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Boflow_mixin_on__field {
  int core(int v) {
    p('fixture.dart:173:7 Boflow_mixin_on__field.core');
    return v;
  }
}

mixin Rcflow_mixin_on__field on Boflow_mixin_on__field {
  int reach(int v) {
    p('fixture.dart:180:7 Rcflow_mixin_on__field.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__field extends Boflow_mixin_on__field with Rcflow_mixin_on__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_on__field() {
  p('fixture.dart:192:6 flow_mixin_on__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__field();
  final r = h.reach(a);
  sink(r);
}

class Boflow_mixin_on__elem {
  int core(int v) {
    p('fixture.dart:206:7 Boflow_mixin_on__elem.core');
    return v;
  }
}

mixin Rcflow_mixin_on__elem on Boflow_mixin_on__elem {
  int reach(int v) {
    p('fixture.dart:213:7 Rcflow_mixin_on__elem.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__elem extends Boflow_mixin_on__elem with Rcflow_mixin_on__elem {}

void flow_mixin_on__elem() {
  p('fixture.dart:221:6 flow_mixin_on__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__elem();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_1__call {
  int core(int v) {
    p('fixture.dart:234:7 Boctrl_1__call.core');
    return v;
  }
}

mixin Rcctrl_1__call on Boctrl_1__call {
  int reach(int v) {
    p('fixture.dart:241:7 Rcctrl_1__call.reach');
    return core(v);
  }
}

class Hoctrl_1__call extends Boctrl_1__call with Rcctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:249:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__call();
  final r = h.reach(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:258:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Boctrl_1__generic {
  int core(int v) {
    p('fixture.dart:265:7 Boctrl_1__generic.core');
    return v;
  }
}

mixin Rcctrl_1__generic on Boctrl_1__generic {
  int reach(int v) {
    p('fixture.dart:272:7 Rcctrl_1__generic.reach');
    return core(v);
  }
}

class Hoctrl_1__generic extends Boctrl_1__generic with Rcctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:280:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:286:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__generic();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_1__file {
  int core(int v) {
    p('fixture.dart:297:7 Boctrl_1__file.core');
    return v;
  }
}

mixin Rcctrl_1__file on Boctrl_1__file {
  int reach(int v) {
    p('fixture.dart:304:7 Rcctrl_1__file.reach');
    return core(v);
  }
}

class Hoctrl_1__file extends Boctrl_1__file with Rcctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:312:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:318:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Boctrl_1__closure {
  int core(int v) {
    p('fixture.dart:325:7 Boctrl_1__closure.core');
    return v;
  }
}

mixin Rcctrl_1__closure on Boctrl_1__closure {
  int reach(int v) {
    p('fixture.dart:332:7 Rcctrl_1__closure.reach');
    return core(v);
  }
}

class Hoctrl_1__closure extends Boctrl_1__closure with Rcctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:340:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:343:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__closure();
    final r = h.reach(a);
    sink(r);
  };
  ctxCl();
}

class Boctrl_1__iface {
  int core(int v) {
    p('fixture.dart:355:7 Boctrl_1__iface.core');
    return v;
  }
}

mixin Rcctrl_1__iface on Boctrl_1__iface {
  int reach(int v) {
    p('fixture.dart:362:7 Rcctrl_1__iface.reach');
    return core(v);
  }
}

class Hoctrl_1__iface extends Boctrl_1__iface with Rcctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:375:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__iface();
    final r = h.reach(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:385:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Boctrl_1__field {
  int core(int v) {
    p('fixture.dart:393:7 Boctrl_1__field.core');
    return v;
  }
}

mixin Rcctrl_1__field on Boctrl_1__field {
  int reach(int v) {
    p('fixture.dart:400:7 Rcctrl_1__field.reach');
    return core(v);
  }
}

class Hoctrl_1__field extends Boctrl_1__field with Rcctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:412:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__field();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_1__elem {
  int core(int v) {
    p('fixture.dart:426:7 Boctrl_1__elem.core');
    return v;
  }
}

mixin Rcctrl_1__elem on Boctrl_1__elem {
  int reach(int v) {
    p('fixture.dart:433:7 Rcctrl_1__elem.reach');
    return core(v);
  }
}

class Hoctrl_1__elem extends Boctrl_1__elem with Rcctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:441:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__elem();
  final r = h.reach(a);
  sink(r);
}

class Boflow_mixin_on_string__call {
  String core(String v) {
    p('fixture.dart:454:10 Boflow_mixin_on_string__call.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__call on Boflow_mixin_on_string__call {
  String reach(String v) {
    p('fixture.dart:461:10 Rcflow_mixin_on_string__call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__call extends Boflow_mixin_on_string__call with Rcflow_mixin_on_string__call {}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:469:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__call();
  final r = h.reach(a);
  sinkString(r);
}

void flow_mixin_on_string__call() {
  p('fixture.dart:478:6 flow_mixin_on_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Boflow_mixin_on_string__generic {
  String core(String v) {
    p('fixture.dart:485:10 Boflow_mixin_on_string__generic.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__generic on Boflow_mixin_on_string__generic {
  String reach(String v) {
    p('fixture.dart:492:10 Rcflow_mixin_on_string__generic.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__generic extends Boflow_mixin_on_string__generic with Rcflow_mixin_on_string__generic {}

void flow_mixin_on_string__generic() {
  p('fixture.dart:500:6 flow_mixin_on_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:506:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__generic();
  final r = h.reach(a);
  sinkString(r);
}

class Boflow_mixin_on_string__file {
  String core(String v) {
    p('fixture.dart:517:10 Boflow_mixin_on_string__file.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__file on Boflow_mixin_on_string__file {
  String reach(String v) {
    p('fixture.dart:524:10 Rcflow_mixin_on_string__file.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__file extends Boflow_mixin_on_string__file with Rcflow_mixin_on_string__file {}

void flow_mixin_on_string__file() {
  p('fixture.dart:532:6 flow_mixin_on_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_mixin_on_string__pkg() {
  p('fixture.dart:538:6 flow_mixin_on_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Boflow_mixin_on_string__closure {
  String core(String v) {
    p('fixture.dart:545:10 Boflow_mixin_on_string__closure.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__closure on Boflow_mixin_on_string__closure {
  String reach(String v) {
    p('fixture.dart:552:10 Rcflow_mixin_on_string__closure.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__closure extends Boflow_mixin_on_string__closure with Rcflow_mixin_on_string__closure {}

void flow_mixin_on_string__closure() {
  p('fixture.dart:560:6 flow_mixin_on_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final h = Hoflow_mixin_on_string__closure();
    final r = h.reach(a);
    sinkString(r);
  };
  ctxCl();
}

class Boflow_mixin_on_string__iface {
  String core(String v) {
    p('fixture.dart:575:10 Boflow_mixin_on_string__iface.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__iface on Boflow_mixin_on_string__iface {
  String reach(String v) {
    p('fixture.dart:582:10 Rcflow_mixin_on_string__iface.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__iface extends Boflow_mixin_on_string__iface with Rcflow_mixin_on_string__iface {}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:595:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Hoflow_mixin_on_string__iface();
    final r = h.reach(a);
    sinkString(r);
  }
}

void flow_mixin_on_string__iface() {
  p('fixture.dart:605:6 flow_mixin_on_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Boflow_mixin_on_string__field {
  String core(String v) {
    p('fixture.dart:613:10 Boflow_mixin_on_string__field.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__field on Boflow_mixin_on_string__field {
  String reach(String v) {
    p('fixture.dart:620:10 Rcflow_mixin_on_string__field.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__field extends Boflow_mixin_on_string__field with Rcflow_mixin_on_string__field {}

class CtxBoxSE {
  String f = "";
}

void flow_mixin_on_string__field() {
  p('fixture.dart:632:6 flow_mixin_on_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__field();
  final r = h.reach(a);
  sinkString(r);
}

class Boflow_mixin_on_string__elem {
  String core(String v) {
    p('fixture.dart:646:10 Boflow_mixin_on_string__elem.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__elem on Boflow_mixin_on_string__elem {
  String reach(String v) {
    p('fixture.dart:653:10 Rcflow_mixin_on_string__elem.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__elem extends Boflow_mixin_on_string__elem with Rcflow_mixin_on_string__elem {}

void flow_mixin_on_string__elem() {
  p('fixture.dart:661:6 flow_mixin_on_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__elem();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_2__call {
  String core(String v) {
    p('fixture.dart:674:10 Boctrl_2__call.core');
    return v;
  }
}

mixin Rcctrl_2__call on Boctrl_2__call {
  String reach(String v) {
    p('fixture.dart:681:10 Rcctrl_2__call.reach');
    return core(v);
  }
}

class Hoctrl_2__call extends Boctrl_2__call with Rcctrl_2__call {}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:689:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__call();
  final r = h.reach(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:698:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Boctrl_2__generic {
  String core(String v) {
    p('fixture.dart:705:10 Boctrl_2__generic.core');
    return v;
  }
}

mixin Rcctrl_2__generic on Boctrl_2__generic {
  String reach(String v) {
    p('fixture.dart:712:10 Rcctrl_2__generic.reach');
    return core(v);
  }
}

class Hoctrl_2__generic extends Boctrl_2__generic with Rcctrl_2__generic {}

void ctrl_2__generic() {
  p('fixture.dart:720:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:726:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__generic();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_2__file {
  String core(String v) {
    p('fixture.dart:737:10 Boctrl_2__file.core');
    return v;
  }
}

mixin Rcctrl_2__file on Boctrl_2__file {
  String reach(String v) {
    p('fixture.dart:744:10 Rcctrl_2__file.reach');
    return core(v);
  }
}

class Hoctrl_2__file extends Boctrl_2__file with Rcctrl_2__file {}

void ctrl_2__file() {
  p('fixture.dart:752:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:758:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Boctrl_2__closure {
  String core(String v) {
    p('fixture.dart:765:10 Boctrl_2__closure.core');
    return v;
  }
}

mixin Rcctrl_2__closure on Boctrl_2__closure {
  String reach(String v) {
    p('fixture.dart:772:10 Rcctrl_2__closure.reach');
    return core(v);
  }
}

class Hoctrl_2__closure extends Boctrl_2__closure with Rcctrl_2__closure {}

void ctrl_2__closure() {
  p('fixture.dart:780:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:783:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final h = Hoctrl_2__closure();
    final r = h.reach(a);
    sinkString(r);
  };
  ctxCl();
}

class Boctrl_2__iface {
  String core(String v) {
    p('fixture.dart:795:10 Boctrl_2__iface.core');
    return v;
  }
}

mixin Rcctrl_2__iface on Boctrl_2__iface {
  String reach(String v) {
    p('fixture.dart:802:10 Rcctrl_2__iface.reach');
    return core(v);
  }
}

class Hoctrl_2__iface extends Boctrl_2__iface with Rcctrl_2__iface {}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:815:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Hoctrl_2__iface();
    final r = h.reach(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:825:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Boctrl_2__field {
  String core(String v) {
    p('fixture.dart:833:10 Boctrl_2__field.core');
    return v;
  }
}

mixin Rcctrl_2__field on Boctrl_2__field {
  String reach(String v) {
    p('fixture.dart:840:10 Rcctrl_2__field.reach');
    return core(v);
  }
}

class Hoctrl_2__field extends Boctrl_2__field with Rcctrl_2__field {}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:852:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__field();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_2__elem {
  String core(String v) {
    p('fixture.dart:866:10 Boctrl_2__elem.core');
    return v;
  }
}

mixin Rcctrl_2__elem on Boctrl_2__elem {
  String reach(String v) {
    p('fixture.dart:873:10 Rcctrl_2__elem.reach');
    return core(v);
  }
}

class Hoctrl_2__elem extends Boctrl_2__elem with Rcctrl_2__elem {}

void ctrl_2__elem() {
  p('fixture.dart:881:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__elem();
  final r = h.reach(a);
  sinkString(r);
}

class Boflow_mixin_on__mixin {
  int core(int v) {
    p('fixture.dart:894:7 Boflow_mixin_on__mixin.core');
    return v;
  }
}

mixin Rcflow_mixin_on__mixin on Boflow_mixin_on__mixin {
  int reach(int v) {
    p('fixture.dart:901:7 Rcflow_mixin_on__mixin.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__mixin extends Boflow_mixin_on__mixin with Rcflow_mixin_on__mixin {}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:910:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__mixin();
    final r = h.reach(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_on__mixin() {
  p('fixture.dart:922:6 flow_mixin_on__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Boctrl_1__mixin {
  int core(int v) {
    p('fixture.dart:930:7 Boctrl_1__mixin.core');
    return v;
  }
}

mixin Rcctrl_1__mixin on Boctrl_1__mixin {
  int reach(int v) {
    p('fixture.dart:937:7 Rcctrl_1__mixin.reach');
    return core(v);
  }
}

class Hoctrl_1__mixin extends Boctrl_1__mixin with Rcctrl_1__mixin {}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:946:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__mixin();
    final r = h.reach(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:958:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Boflow_mixin_on_string__mixin {
  String core(String v) {
    p('fixture.dart:966:10 Boflow_mixin_on_string__mixin.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__mixin on Boflow_mixin_on_string__mixin {
  String reach(String v) {
    p('fixture.dart:973:10 Rcflow_mixin_on_string__mixin.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__mixin extends Boflow_mixin_on_string__mixin with Rcflow_mixin_on_string__mixin {}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:982:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Hoflow_mixin_on_string__mixin();
    final r = h.reach(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_mixin_on_string__mixin() {
  p('fixture.dart:994:6 flow_mixin_on_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Boctrl_2__mixin {
  String core(String v) {
    p('fixture.dart:1002:10 Boctrl_2__mixin.core');
    return v;
  }
}

mixin Rcctrl_2__mixin on Boctrl_2__mixin {
  String reach(String v) {
    p('fixture.dart:1009:10 Rcctrl_2__mixin.reach');
    return core(v);
  }
}

class Hoctrl_2__mixin extends Boctrl_2__mixin with Rcctrl_2__mixin {}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1018:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Hoctrl_2__mixin();
    final r = h.reach(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1030:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__call': flow_mixin_on__call, 'flow_mixin_on__generic': flow_mixin_on__generic, 'flow_mixin_on__file': flow_mixin_on__file, 'flow_mixin_on__pkg': flow_mixin_on__pkg, 'flow_mixin_on__closure': flow_mixin_on__closure, 'flow_mixin_on__iface': flow_mixin_on__iface, 'flow_mixin_on__field': flow_mixin_on__field, 'flow_mixin_on__elem': flow_mixin_on__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_on_string__call': flow_mixin_on_string__call, 'flow_mixin_on_string__generic': flow_mixin_on_string__generic, 'flow_mixin_on_string__file': flow_mixin_on_string__file, 'flow_mixin_on_string__pkg': flow_mixin_on_string__pkg, 'flow_mixin_on_string__closure': flow_mixin_on_string__closure, 'flow_mixin_on_string__iface': flow_mixin_on_string__iface, 'flow_mixin_on_string__field': flow_mixin_on_string__field, 'flow_mixin_on_string__elem': flow_mixin_on_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_mixin_on__mixin': flow_mixin_on__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_mixin_on_string__mixin': flow_mixin_on_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
