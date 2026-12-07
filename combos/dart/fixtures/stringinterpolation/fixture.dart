import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__call {
  final int n;
  Tagflow_to_string__call(this.n);
  @override
  String toString() {
    p('fixture.dart:14:10 Tagflow_to_string__call.toString');
    return 'tag$n';
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

void flow_to_string__call() {
  p('fixture.dart:31:6 flow_to_string__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Tagflow_to_string__generic {
  final int n;
  Tagflow_to_string__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:41:10 Tagflow_to_string__generic.toString');
    return 'tag$n';
  }
}

void flow_to_string__generic() {
  p('fixture.dart:47:6 flow_to_string__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string__closure {
  final int n;
  Tagflow_to_string__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:69:10 Tagflow_to_string__closure.toString');
    return 'tag$n';
  }
}

void flow_to_string__closure() {
  p('fixture.dart:75:6 flow_to_string__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:78:17 func-lit');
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
    p('fixture.dart:95:10 Tagflow_to_string__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:106:8 CtxImplI.run');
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
  p('fixture.dart:118:6 flow_to_string__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Tagflow_to_string__field {
  final int n;
  Tagflow_to_string__field(this.n);
  @override
  String toString() {
    p('fixture.dart:129:10 Tagflow_to_string__field.toString');
    return 'tag$n';
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_to_string__field() {
  p('fixture.dart:139:6 flow_to_string__field');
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
    p('fixture.dart:158:10 Tagflow_to_string__elem.toString');
    return 'tag$n';
  }
}

void flow_to_string__elem() {
  p('fixture.dart:164:6 flow_to_string__elem');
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
    p('fixture.dart:182:10 Tagctrl_1__call.toString');
    return 'tag$n';
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:188:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:199:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Tagctrl_1__generic {
  final int n;
  Tagctrl_1__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:209:10 Tagctrl_1__generic.toString');
    return 'tag$n';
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
  final o = Tagctrl_1__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_1__closure {
  final int n;
  Tagctrl_1__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:237:10 Tagctrl_1__closure.toString');
    return 'tag$n';
  }
}

void ctrl_1__closure() {
  p('fixture.dart:243:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:246:17 func-lit');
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
    p('fixture.dart:263:10 Tagctrl_1__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:274:8 CtxImplC.run');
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
  p('fixture.dart:286:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Tagctrl_1__field {
  final int n;
  Tagctrl_1__field(this.n);
  @override
  String toString() {
    p('fixture.dart:297:10 Tagctrl_1__field.toString');
    return 'tag$n';
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:307:6 ctrl_1__field');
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
    p('fixture.dart:326:10 Tagctrl_1__elem.toString');
    return 'tag$n';
  }
}

void ctrl_1__elem() {
  p('fixture.dart:332:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__call': flow_to_string__call, 'flow_to_string__generic': flow_to_string__generic, 'flow_to_string__closure': flow_to_string__closure, 'flow_to_string__iface': flow_to_string__iface, 'flow_to_string__field': flow_to_string__field, 'flow_to_string__elem': flow_to_string__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
