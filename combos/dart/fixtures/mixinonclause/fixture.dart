import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Bsflow_mixin_on_super_arg__call.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__call on Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:21:7 Moflow_mixin_on_super_arg__call.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__call extends Bsflow_mixin_on_super_arg__call with Moflow_mixin_on_super_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:29:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_on_super_arg__call() {
  p('fixture.dart:38:6 flow_mixin_on_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:45:7 Bsflow_mixin_on_super_arg__generic.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__generic on Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:52:7 Moflow_mixin_on_super_arg__generic.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__generic extends Bsflow_mixin_on_super_arg__generic with Moflow_mixin_on_super_arg__generic {}

void flow_mixin_on_super_arg__generic() {
  p('fixture.dart:60:6 flow_mixin_on_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_mixin_on_super_arg__file {
  int pass(int v) {
    p('fixture.dart:77:7 Bsflow_mixin_on_super_arg__file.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__file on Bsflow_mixin_on_super_arg__file {
  int pass(int v) {
    p('fixture.dart:84:7 Moflow_mixin_on_super_arg__file.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__file extends Bsflow_mixin_on_super_arg__file with Moflow_mixin_on_super_arg__file {}

void flow_mixin_on_super_arg__file() {
  p('fixture.dart:92:6 flow_mixin_on_super_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_on_super_arg__pkg() {
  p('fixture.dart:98:6 flow_mixin_on_super_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:105:7 Bsflow_mixin_on_super_arg__closure.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__closure on Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:112:7 Moflow_mixin_on_super_arg__closure.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__closure extends Bsflow_mixin_on_super_arg__closure with Moflow_mixin_on_super_arg__closure {}

void flow_mixin_on_super_arg__closure() {
  p('fixture.dart:120:6 flow_mixin_on_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:135:7 Bsflow_mixin_on_super_arg__iface.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__iface on Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:142:7 Moflow_mixin_on_super_arg__iface.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__iface extends Bsflow_mixin_on_super_arg__iface with Moflow_mixin_on_super_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:155:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_on_super_arg__iface() {
  p('fixture.dart:165:6 flow_mixin_on_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:173:7 Bsflow_mixin_on_super_arg__field.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__field on Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:180:7 Moflow_mixin_on_super_arg__field.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__field extends Bsflow_mixin_on_super_arg__field with Moflow_mixin_on_super_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_on_super_arg__field() {
  p('fixture.dart:192:6 flow_mixin_on_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:206:7 Bsflow_mixin_on_super_arg__elem.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__elem on Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:213:7 Moflow_mixin_on_super_arg__elem.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__elem extends Bsflow_mixin_on_super_arg__elem with Moflow_mixin_on_super_arg__elem {}

void flow_mixin_on_super_arg__elem() {
  p('fixture.dart:221:6 flow_mixin_on_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:234:7 Bsctrl_1__call.pass');
    return v;
  }
}

mixin Moctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:241:7 Moctrl_1__call.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__call extends Bsctrl_1__call with Moctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:249:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:258:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:265:7 Bsctrl_1__generic.pass');
    return v;
  }
}

mixin Moctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:272:7 Moctrl_1__generic.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__generic extends Bsctrl_1__generic with Moctrl_1__generic {}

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
  final h = Hsctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:297:7 Bsctrl_1__file.pass');
    return v;
  }
}

mixin Moctrl_1__file on Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:304:7 Moctrl_1__file.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__file extends Bsctrl_1__file with Moctrl_1__file {}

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

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:325:7 Bsctrl_1__closure.pass');
    return v;
  }
}

mixin Moctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:332:7 Moctrl_1__closure.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__closure extends Bsctrl_1__closure with Moctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:340:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:343:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:355:7 Bsctrl_1__iface.pass');
    return v;
  }
}

mixin Moctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:362:7 Moctrl_1__iface.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__iface extends Bsctrl_1__iface with Moctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:375:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__iface();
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

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:393:7 Bsctrl_1__field.pass');
    return v;
  }
}

mixin Moctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:400:7 Moctrl_1__field.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__field extends Bsctrl_1__field with Moctrl_1__field {}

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
  final h = Hsctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:426:7 Bsctrl_1__elem.pass');
    return v;
  }
}

mixin Moctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:433:7 Moctrl_1__elem.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__elem extends Bsctrl_1__elem with Moctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:441:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__call': flow_mixin_on_super_arg__call, 'flow_mixin_on_super_arg__generic': flow_mixin_on_super_arg__generic, 'flow_mixin_on_super_arg__file': flow_mixin_on_super_arg__file, 'flow_mixin_on_super_arg__pkg': flow_mixin_on_super_arg__pkg, 'flow_mixin_on_super_arg__closure': flow_mixin_on_super_arg__closure, 'flow_mixin_on_super_arg__iface': flow_mixin_on_super_arg__iface, 'flow_mixin_on_super_arg__field': flow_mixin_on_super_arg__field, 'flow_mixin_on_super_arg__elem': flow_mixin_on_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
