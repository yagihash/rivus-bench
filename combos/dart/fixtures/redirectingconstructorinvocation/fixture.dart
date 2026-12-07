import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field__call {
  final int b;

  Rcflow_redirect_arg_field__call(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__call.named(int y) : b = y {
    p('fixture.dart:19:35 Rcflow_redirect_arg_field__call.named');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__call(a).b;
  sink(r);
}

void flow_redirect_arg_field__call() {
  p('fixture.dart:32:6 flow_redirect_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Rcflow_redirect_arg_field__generic {
  final int b;

  Rcflow_redirect_arg_field__generic(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__generic.named(int y) : b = y {
    p('fixture.dart:44:38 Rcflow_redirect_arg_field__generic.named');
  }
}

void flow_redirect_arg_field__generic() {
  p('fixture.dart:49:6 flow_redirect_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__generic(a).b;
  sink(r);
}

class Rcflow_redirect_arg_field__file {
  final int b;

  Rcflow_redirect_arg_field__file(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__file.named(int y) : b = y {
    p('fixture.dart:70:35 Rcflow_redirect_arg_field__file.named');
  }
}

void flow_redirect_arg_field__file() {
  p('fixture.dart:75:6 flow_redirect_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_redirect_arg_field__pkg() {
  p('fixture.dart:81:6 flow_redirect_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Rcflow_redirect_arg_field__closure {
  final int b;

  Rcflow_redirect_arg_field__closure(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__closure.named(int y) : b = y {
    p('fixture.dart:93:38 Rcflow_redirect_arg_field__closure.named');
  }
}

void flow_redirect_arg_field__closure() {
  p('fixture.dart:98:6 flow_redirect_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Rcflow_redirect_arg_field__iface {
  final int b;

  Rcflow_redirect_arg_field__iface(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__iface.named(int y) : b = y {
    p('fixture.dart:117:36 Rcflow_redirect_arg_field__iface.named');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__iface(a).b;
    sink(r);
  }
}

void flow_redirect_arg_field__iface() {
  p('fixture.dart:136:6 flow_redirect_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Rcflow_redirect_arg_field__field {
  final int b;

  Rcflow_redirect_arg_field__field(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__field.named(int y) : b = y {
    p('fixture.dart:149:36 Rcflow_redirect_arg_field__field.named');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_redirect_arg_field__field() {
  p('fixture.dart:158:6 flow_redirect_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__field(a).b;
  sink(r);
}

class Rcflow_redirect_arg_field__elem {
  final int b;

  Rcflow_redirect_arg_field__elem(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__elem.named(int y) : b = y {
    p('fixture.dart:176:35 Rcflow_redirect_arg_field__elem.named');
  }
}

void flow_redirect_arg_field__elem() {
  p('fixture.dart:181:6 flow_redirect_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__elem(a).b;
  sink(r);
}

class Rcctrl_1__call {
  final int b;

  Rcctrl_1__call(int v)
      : this.named(v);

  Rcctrl_1__call.named(int y) : b = y {
    p('fixture.dart:198:18 Rcctrl_1__call.named');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:203:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__call(a).b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:211:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Rcctrl_1__generic {
  final int b;

  Rcctrl_1__generic(int v)
      : this.named(v);

  Rcctrl_1__generic.named(int y) : b = y {
    p('fixture.dart:223:21 Rcctrl_1__generic.named');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:228:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:234:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__generic(a).b;
  sink(r);
}

class Rcctrl_1__file {
  final int b;

  Rcctrl_1__file(int v)
      : this.named(v);

  Rcctrl_1__file.named(int y) : b = y {
    p('fixture.dart:249:18 Rcctrl_1__file.named');
  }
}

void ctrl_1__file() {
  p('fixture.dart:254:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:260:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Rcctrl_1__closure {
  final int b;

  Rcctrl_1__closure(int v)
      : this.named(v);

  Rcctrl_1__closure.named(int y) : b = y {
    p('fixture.dart:272:21 Rcctrl_1__closure.named');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:277:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Rcctrl_1__iface {
  final int b;

  Rcctrl_1__iface(int v)
      : this.named(v);

  Rcctrl_1__iface.named(int y) : b = y {
    p('fixture.dart:296:19 Rcctrl_1__iface.named');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:306:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__iface(a).b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:315:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Rcctrl_1__field {
  final int b;

  Rcctrl_1__field(int v)
      : this.named(v);

  Rcctrl_1__field.named(int y) : b = y {
    p('fixture.dart:328:19 Rcctrl_1__field.named');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:337:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__field(a).b;
  sink(r);
}

class Rcctrl_1__elem {
  final int b;

  Rcctrl_1__elem(int v)
      : this.named(v);

  Rcctrl_1__elem.named(int y) : b = y {
    p('fixture.dart:355:18 Rcctrl_1__elem.named');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:360:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__elem(a).b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__call': flow_redirect_arg_field__call, 'flow_redirect_arg_field__generic': flow_redirect_arg_field__generic, 'flow_redirect_arg_field__file': flow_redirect_arg_field__file, 'flow_redirect_arg_field__pkg': flow_redirect_arg_field__pkg, 'flow_redirect_arg_field__closure': flow_redirect_arg_field__closure, 'flow_redirect_arg_field__iface': flow_redirect_arg_field__iface, 'flow_redirect_arg_field__field': flow_redirect_arg_field__field, 'flow_redirect_arg_field__elem': flow_redirect_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
