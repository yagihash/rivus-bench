import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:12:16 Ixflow_store_load__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:16:17 Ixflow_store_load__call.[]=');
    _v = x;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__call() {
  p('fixture.dart:32:6 flow_store_load__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:41:16 Ixflow_store_load__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:45:17 Ixflow_store_load__generic.[]=');
    _v = x;
  }
}

void flow_store_load__generic() {
  p('fixture.dart:51:6 flow_store_load__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic();
  b[0] = a;
  final r = b[1];
  return r;
}

class Ixflow_store_load__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:71:16 Ixflow_store_load__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:75:17 Ixflow_store_load__closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure() {
  p('fixture.dart:81:6 flow_store_load__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:84:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:99:16 Ixflow_store_load__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:103:17 Ixflow_store_load__iface.[]=');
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
    final b = Ixflow_store_load__iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void flow_store_load__iface() {
  p('fixture.dart:125:6 flow_store_load__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:135:16 Ixflow_store_load__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:139:17 Ixflow_store_load__field.[]=');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:148:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

void flow_store_load__field() {
  p('fixture.dart:159:6 flow_store_load__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixflow_store_load__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:170:16 Ixflow_store_load__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:174:17 Ixflow_store_load__elem.[]=');
    _v = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:180:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__elem();
  b[0] = a;
  final r = b[1];
  return <int>[r];
}

void flow_store_load__elem() {
  p('fixture.dart:190:6 flow_store_load__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ixctrl_1__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:200:16 Ixctrl_1__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:204:17 Ixctrl_1__call.[]=');
    _v = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:210:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:220:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Ixctrl_1__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:229:16 Ixctrl_1__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:233:17 Ixctrl_1__generic.[]=');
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
  final b = Ixctrl_1__generic();
  b[0] = a;
  final r = b[1];
  return r;
}

class Ixctrl_1__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:259:16 Ixctrl_1__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:263:17 Ixctrl_1__closure.[]=');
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
    final b = Ixctrl_1__closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:287:16 Ixctrl_1__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:291:17 Ixctrl_1__iface.[]=');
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
    final b = Ixctrl_1__iface();
    b[0] = a;
    final r = b[1];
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

class Ixctrl_1__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:323:16 Ixctrl_1__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:327:17 Ixctrl_1__field.[]=');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__field();
    b[0] = a;
    final r = b[1];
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

class Ixctrl_1__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:358:16 Ixctrl_1__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:362:17 Ixctrl_1__elem.[]=');
    _v = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:368:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__elem();
  b[0] = a;
  final r = b[1];
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:378:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call': flow_store_load__call, 'flow_store_load__generic': flow_store_load__generic, 'flow_store_load__closure': flow_store_load__closure, 'flow_store_load__iface': flow_store_load__iface, 'flow_store_load__field': flow_store_load__field, 'flow_store_load__elem': flow_store_load__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
