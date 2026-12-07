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

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__call': flow_this_field_chain__call, 'flow_this_field_chain__generic': flow_this_field_chain__generic, 'flow_this_field_chain__file': flow_this_field_chain__file, 'flow_this_field_chain__pkg': flow_this_field_chain__pkg, 'flow_this_field_chain__closure': flow_this_field_chain__closure, 'flow_this_field_chain__iface': flow_this_field_chain__iface, 'flow_this_field_chain__field': flow_this_field_chain__field, 'flow_this_field_chain__elem': flow_this_field_chain__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
