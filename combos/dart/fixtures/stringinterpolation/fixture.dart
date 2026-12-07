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

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__call': flow_to_string__call, 'flow_to_string__generic': flow_to_string__generic, 'flow_to_string__file': flow_to_string__file, 'flow_to_string__pkg': flow_to_string__pkg, 'flow_to_string__closure': flow_to_string__closure, 'flow_to_string__iface': flow_to_string__iface, 'flow_to_string__field': flow_to_string__field, 'flow_to_string__elem': flow_to_string__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
