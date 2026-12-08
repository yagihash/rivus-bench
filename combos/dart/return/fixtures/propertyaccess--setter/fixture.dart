import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get__call {
  int _v = 0;
  int get v {
    p('fixture.dart:12:11 Bxflow_set_get__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:16:7 Bxflow_set_get__call.v');
    _v = x;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__call();
  b.v = a;
  final r = b.v;
  return r;
}

void flow_set_get__call() {
  p('fixture.dart:32:6 flow_set_get__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:41:11 Bxflow_set_get__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:45:7 Bxflow_set_get__generic.v');
    _v = x;
  }
}

void flow_set_get__generic() {
  p('fixture.dart:51:6 flow_set_get__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__generic();
  b.v = a;
  final r = b.v;
  return r;
}

class Bxflow_set_get__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:71:11 Bxflow_set_get__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:75:7 Bxflow_set_get__closure.v');
    _v = x;
  }
}

void flow_set_get__closure() {
  p('fixture.dart:81:6 flow_set_get__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:84:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__closure();
    b.v = a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_set_get__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:99:11 Bxflow_set_get__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:103:7 Bxflow_set_get__iface.v');
    _v = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:114:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__iface();
    b.v = a;
    final r = b.v;
    return r;
  }
}

void flow_set_get__iface() {
  p('fixture.dart:125:6 flow_set_get__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_set_get__field {
  int _v = 0;
  int get v {
    p('fixture.dart:135:11 Bxflow_set_get__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:139:7 Bxflow_set_get__field.v');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:148:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__field();
    b.v = a;
    final r = b.v;
    this.f = r;
  }
}

void flow_set_get__field() {
  p('fixture.dart:159:6 flow_set_get__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_set_get__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:170:11 Bxflow_set_get__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:174:7 Bxflow_set_get__elem.v');
    _v = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:180:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__elem();
  b.v = a;
  final r = b.v;
  return <int>[r];
}

void flow_set_get__elem() {
  p('fixture.dart:190:6 flow_set_get__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  int _v = 0;
  int get v {
    p('fixture.dart:200:11 Bxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:204:7 Bxctrl_1__call.v');
    _v = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:210:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  b.v = a;
  final r = b.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:220:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:229:11 Bxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:233:7 Bxctrl_1__generic.v');
    _v = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:239:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:246:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  b.v = a;
  final r = b.v;
  return r;
}

class Bxctrl_1__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:259:11 Bxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:263:7 Bxctrl_1__closure.v');
    _v = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:269:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:272:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    b.v = a;
    final r = b.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:287:11 Bxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:291:7 Bxctrl_1__iface.v');
    _v = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:302:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    b.v = a;
    final r = b.v;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:313:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__field {
  int _v = 0;
  int get v {
    p('fixture.dart:323:11 Bxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:327:7 Bxctrl_1__field.v');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__field();
    b.v = a;
    final r = b.v;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:347:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxctrl_1__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:358:11 Bxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:362:7 Bxctrl_1__elem.v');
    _v = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:368:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  b.v = a;
  final r = b.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:378:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__call': flow_set_get__call, 'flow_set_get__generic': flow_set_get__generic, 'flow_set_get__closure': flow_set_get__closure, 'flow_set_get__iface': flow_set_get__iface, 'flow_set_get__field': flow_set_get__field, 'flow_set_get__elem': flow_set_get__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
