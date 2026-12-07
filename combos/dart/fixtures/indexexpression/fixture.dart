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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__call() {
  p('fixture.dart:32:6 flow_store_load__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ixflow_store_load__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:40:16 Ixflow_store_load__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:44:17 Ixflow_store_load__generic.[]=');
    _v = x;
  }
}

void flow_store_load__generic() {
  p('fixture.dart:50:6 flow_store_load__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:56:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:69:16 Ixflow_store_load__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:73:17 Ixflow_store_load__closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure() {
  p('fixture.dart:79:6 flow_store_load__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:82:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixflow_store_load__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:96:16 Ixflow_store_load__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:100:17 Ixflow_store_load__iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:111:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__iface() {
  p('fixture.dart:122:6 flow_store_load__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ixflow_store_load__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:131:16 Ixflow_store_load__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:135:17 Ixflow_store_load__field.[]=');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_store_load__field() {
  p('fixture.dart:145:6 flow_store_load__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:161:16 Ixflow_store_load__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:165:17 Ixflow_store_load__elem.[]=');
    _v = x;
  }
}

void flow_store_load__elem() {
  p('fixture.dart:171:6 flow_store_load__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:186:16 Ixctrl_1__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:190:17 Ixctrl_1__call.[]=');
    _v = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:196:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:206:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ixctrl_1__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:214:16 Ixctrl_1__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:218:17 Ixctrl_1__generic.[]=');
    _v = x;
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
  final b = Ixctrl_1__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:243:16 Ixctrl_1__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:247:17 Ixctrl_1__closure.[]=');
    _v = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:253:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:256:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixctrl_1__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:270:16 Ixctrl_1__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:274:17 Ixctrl_1__iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:285:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:296:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ixctrl_1__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:305:16 Ixctrl_1__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:309:17 Ixctrl_1__field.[]=');
    _v = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:319:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:335:16 Ixctrl_1__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:339:17 Ixctrl_1__elem.[]=');
    _v = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:345:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call': flow_store_load__call, 'flow_store_load__generic': flow_store_load__generic, 'flow_store_load__closure': flow_store_load__closure, 'flow_store_load__iface': flow_store_load__iface, 'flow_store_load__field': flow_store_load__field, 'flow_store_load__elem': flow_store_load__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
