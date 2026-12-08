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

int ctxCallI(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

void flow_to_string__call() {
  p('fixture.dart:31:6 flow_to_string__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__generic {
  final int n;
  Tagflow_to_string__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:42:10 Tagflow_to_string__generic.toString');
    return 'tag$n';
  }
}

void flow_to_string__generic() {
  p('fixture.dart:48:6 flow_to_string__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

class Tagflow_to_string__closure {
  final int n;
  Tagflow_to_string__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:71:10 Tagflow_to_string__closure.toString');
    return 'tag$n';
  }
}

void flow_to_string__closure() {
  p('fixture.dart:77:6 flow_to_string__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:80:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Tagflow_to_string__iface {
  final int n;
  Tagflow_to_string__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:98:10 Tagflow_to_string__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:109:7 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

void flow_to_string__iface() {
  p('fixture.dart:121:6 flow_to_string__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Tagflow_to_string__field {
  final int n;
  Tagflow_to_string__field(this.n);
  @override
  String toString() {
    p('fixture.dart:133:10 Tagflow_to_string__field.toString');
    return 'tag$n';
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:142:8 CtxBoxI.run');
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__field(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    this.f = r;
  }
}

void flow_to_string__field() {
  p('fixture.dart:154:6 flow_to_string__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Tagflow_to_string__elem {
  final int n;
  Tagflow_to_string__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:167:10 Tagflow_to_string__elem.toString');
    return 'tag$n';
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:173:11 ctxElemI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return <int>[r];
}

void flow_to_string__elem() {
  p('fixture.dart:184:6 flow_to_string__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Tagctrl_1__call {
  final int n;
  Tagctrl_1__call(this.n);
  @override
  String toString() {
    p('fixture.dart:196:10 Tagctrl_1__call.toString');
    return 'tag$n';
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:202:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__call(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:213:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Tagctrl_1__generic {
  final int n;
  Tagctrl_1__generic(this.n);
  @override
  String toString() {
    p('fixture.dart:224:10 Tagctrl_1__generic.toString');
    return 'tag$n';
  }
}

void ctrl_1__generic() {
  p('fixture.dart:230:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:237:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__generic(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

class Tagctrl_1__closure {
  final int n;
  Tagctrl_1__closure(this.n);
  @override
  String toString() {
    p('fixture.dart:253:10 Tagctrl_1__closure.toString');
    return 'tag$n';
  }
}

void ctrl_1__closure() {
  p('fixture.dart:259:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:262:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__closure(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Tagctrl_1__iface {
  final int n;
  Tagctrl_1__iface(this.n);
  @override
  String toString() {
    p('fixture.dart:280:10 Tagctrl_1__iface.toString');
    return 'tag$n';
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:291:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__iface(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Tagctrl_1__field {
  final int n;
  Tagctrl_1__field(this.n);
  @override
  String toString() {
    p('fixture.dart:315:10 Tagctrl_1__field.toString');
    return 'tag$n';
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:324:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__field(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:336:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Tagctrl_1__elem {
  final int n;
  Tagctrl_1__elem(this.n);
  @override
  String toString() {
    p('fixture.dart:349:10 Tagctrl_1__elem.toString');
    return 'tag$n';
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:355:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__elem(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:366:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__call': flow_to_string__call, 'flow_to_string__generic': flow_to_string__generic, 'flow_to_string__closure': flow_to_string__closure, 'flow_to_string__iface': flow_to_string__iface, 'flow_to_string__field': flow_to_string__field, 'flow_to_string__elem': flow_to_string__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
