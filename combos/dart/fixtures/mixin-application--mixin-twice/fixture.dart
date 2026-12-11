import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:14:7 Fiflow_mixin_twice__call.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__call on Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:21:7 Seflow_mixin_twice__call.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__call with Fiflow_mixin_twice__call, Seflow_mixin_twice__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:29:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_twice__call() {
  p('fixture.dart:38:6 flow_mixin_twice__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:45:7 Fiflow_mixin_twice__generic.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__generic on Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:52:7 Seflow_mixin_twice__generic.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__generic with Fiflow_mixin_twice__generic, Seflow_mixin_twice__generic {}

void flow_mixin_twice__generic() {
  p('fixture.dart:60:6 flow_mixin_twice__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:77:7 Fiflow_mixin_twice__file.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__file on Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:84:7 Seflow_mixin_twice__file.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__file with Fiflow_mixin_twice__file, Seflow_mixin_twice__file {}

void flow_mixin_twice__file() {
  p('fixture.dart:92:6 flow_mixin_twice__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_twice__pkg() {
  p('fixture.dart:98:6 flow_mixin_twice__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

mixin Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:105:7 Fiflow_mixin_twice__closure.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__closure on Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:112:7 Seflow_mixin_twice__closure.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__closure with Fiflow_mixin_twice__closure, Seflow_mixin_twice__closure {}

void flow_mixin_twice__closure() {
  p('fixture.dart:120:6 flow_mixin_twice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:135:7 Fiflow_mixin_twice__iface.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__iface on Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:142:7 Seflow_mixin_twice__iface.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__iface with Fiflow_mixin_twice__iface, Seflow_mixin_twice__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:155:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_twice__iface() {
  p('fixture.dart:165:6 flow_mixin_twice__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:173:7 Fiflow_mixin_twice__field.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__field on Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:180:7 Seflow_mixin_twice__field.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__field with Fiflow_mixin_twice__field, Seflow_mixin_twice__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_twice__field() {
  p('fixture.dart:192:6 flow_mixin_twice__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__field();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:206:7 Fiflow_mixin_twice__elem.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__elem on Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:213:7 Seflow_mixin_twice__elem.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__elem with Fiflow_mixin_twice__elem, Seflow_mixin_twice__elem {}

void flow_mixin_twice__elem() {
  p('fixture.dart:221:6 flow_mixin_twice__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:234:7 Fictrl_1__call.pass');
    return v;
  }
}

mixin Sectrl_1__call on Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:241:7 Sectrl_1__call.pass');
    return super.pass(v);
  }
}

class Htctrl_1__call with Fictrl_1__call, Sectrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:249:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:258:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:265:7 Fictrl_1__generic.pass');
    return v;
  }
}

mixin Sectrl_1__generic on Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:272:7 Sectrl_1__generic.pass');
    return super.pass(v);
  }
}

class Htctrl_1__generic with Fictrl_1__generic, Sectrl_1__generic {}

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
  final h = Htctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:297:7 Fictrl_1__file.pass');
    return v;
  }
}

mixin Sectrl_1__file on Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:304:7 Sectrl_1__file.pass');
    return super.pass(v);
  }
}

class Htctrl_1__file with Fictrl_1__file, Sectrl_1__file {}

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

mixin Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:325:7 Fictrl_1__closure.pass');
    return v;
  }
}

mixin Sectrl_1__closure on Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:332:7 Sectrl_1__closure.pass');
    return super.pass(v);
  }
}

class Htctrl_1__closure with Fictrl_1__closure, Sectrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:340:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:343:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:355:7 Fictrl_1__iface.pass');
    return v;
  }
}

mixin Sectrl_1__iface on Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:362:7 Sectrl_1__iface.pass');
    return super.pass(v);
  }
}

class Htctrl_1__iface with Fictrl_1__iface, Sectrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:375:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:385:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:393:7 Fictrl_1__field.pass');
    return v;
  }
}

mixin Sectrl_1__field on Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:400:7 Sectrl_1__field.pass');
    return super.pass(v);
  }
}

class Htctrl_1__field with Fictrl_1__field, Sectrl_1__field {}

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
  final h = Htctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:426:7 Fictrl_1__elem.pass');
    return v;
  }
}

mixin Sectrl_1__elem on Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:433:7 Sectrl_1__elem.pass');
    return super.pass(v);
  }
}

class Htctrl_1__elem with Fictrl_1__elem, Sectrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:441:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice__call': flow_mixin_twice__call, 'flow_mixin_twice__generic': flow_mixin_twice__generic, 'flow_mixin_twice__file': flow_mixin_twice__file, 'flow_mixin_twice__pkg': flow_mixin_twice__pkg, 'flow_mixin_twice__closure': flow_mixin_twice__closure, 'flow_mixin_twice__iface': flow_mixin_twice__iface, 'flow_mixin_twice__field': flow_mixin_twice__field, 'flow_mixin_twice__elem': flow_mixin_twice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
