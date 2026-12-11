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

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__call': flow_mixin_on__call, 'flow_mixin_on__generic': flow_mixin_on__generic, 'flow_mixin_on__file': flow_mixin_on__file, 'flow_mixin_on__pkg': flow_mixin_on__pkg, 'flow_mixin_on__closure': flow_mixin_on__closure, 'flow_mixin_on__iface': flow_mixin_on__iface, 'flow_mixin_on__field': flow_mixin_on__field, 'flow_mixin_on__elem': flow_mixin_on__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
