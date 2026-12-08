import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__call(int v, int w, int c) {
  p('fixture.dart:10:5 fflow_return_early__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__call(a, b, c);
  return r;
}

void flow_return_early__call() {
  p('fixture.dart:28:6 flow_return_early__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int fflow_return_early__generic(int v, int w, int c) {
  p('fixture.dart:35:5 fflow_return_early__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__generic() {
  p('fixture.dart:43:6 flow_return_early__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__generic(a, b, c);
  return r;
}

int fflow_return_early__closure(int v, int w, int c) {
  p('fixture.dart:61:5 fflow_return_early__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__closure() {
  p('fixture.dart:69:6 flow_return_early__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fflow_return_early__iface(int v, int w, int c) {
  p('fixture.dart:85:5 fflow_return_early__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:98:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__iface(a, b, c);
    return r;
  }
}

void flow_return_early__iface() {
  p('fixture.dart:109:6 flow_return_early__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fflow_return_early__field(int v, int w, int c) {
  p('fixture.dart:117:5 fflow_return_early__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:128:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__field(a, b, c);
    this.f = r;
  }
}

void flow_return_early__field() {
  p('fixture.dart:139:6 flow_return_early__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fflow_return_early__elem(int v, int w, int c) {
  p('fixture.dart:148:5 fflow_return_early__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:156:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__elem(a, b, c);
  return <int>[r];
}

void flow_return_early__elem() {
  p('fixture.dart:166:6 flow_return_early__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int fflow_return_cond__call(int v, int w, int c) {
  p('fixture.dart:174:5 fflow_return_cond__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:182:5 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__call(a, b, c);
  return r;
}

void flow_return_cond__call() {
  p('fixture.dart:192:6 flow_return_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int fflow_return_cond__generic(int v, int w, int c) {
  p('fixture.dart:199:5 fflow_return_cond__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__generic() {
  p('fixture.dart:207:6 flow_return_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:214:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__generic(a, b, c);
  return r;
}

int fflow_return_cond__closure(int v, int w, int c) {
  p('fixture.dart:225:5 fflow_return_cond__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__closure() {
  p('fixture.dart:233:6 flow_return_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:236:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fflow_return_cond__iface(int v, int w, int c) {
  p('fixture.dart:249:5 fflow_return_cond__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:262:7 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__iface(a, b, c);
    return r;
  }
}

void flow_return_cond__iface() {
  p('fixture.dart:273:6 flow_return_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fflow_return_cond__field(int v, int w, int c) {
  p('fixture.dart:281:5 fflow_return_cond__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:292:8 CtxBoxI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__field(a, b, c);
    this.f = r;
  }
}

void flow_return_cond__field() {
  p('fixture.dart:303:6 flow_return_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fflow_return_cond__elem(int v, int w, int c) {
  p('fixture.dart:312:5 fflow_return_cond__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:320:11 ctxElemI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__elem(a, b, c);
  return <int>[r];
}

void flow_return_cond__elem() {
  p('fixture.dart:330:6 flow_return_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int fctrl_1__call(int v, int w, int c) {
  p('fixture.dart:338:5 fctrl_1__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:346:5 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__call(a, b, c);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:356:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int fctrl_1__generic(int v, int w, int c) {
  p('fixture.dart:363:5 fctrl_1__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__generic() {
  p('fixture.dart:371:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:378:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__generic(a, b, c);
  return r;
}

int fctrl_1__closure(int v, int w, int c) {
  p('fixture.dart:389:5 fctrl_1__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__closure() {
  p('fixture.dart:397:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:400:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__closure(a, b, c);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int fctrl_1__iface(int v, int w, int c) {
  p('fixture.dart:413:5 fctrl_1__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:426:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__iface(a, b, c);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:437:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int fctrl_1__field(int v, int w, int c) {
  p('fixture.dart:445:5 fctrl_1__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:456:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__field(a, b, c);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:467:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int fctrl_1__elem(int v, int w, int c) {
  p('fixture.dart:476:5 fctrl_1__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:484:11 ctxElemC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__elem(a, b, c);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:494:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__call': flow_return_early__call, 'flow_return_early__generic': flow_return_early__generic, 'flow_return_early__closure': flow_return_early__closure, 'flow_return_early__iface': flow_return_early__iface, 'flow_return_early__field': flow_return_early__field, 'flow_return_early__elem': flow_return_early__elem, 'flow_return_cond__call': flow_return_cond__call, 'flow_return_cond__generic': flow_return_cond__generic, 'flow_return_cond__closure': flow_return_cond__closure, 'flow_return_cond__iface': flow_return_cond__iface, 'flow_return_cond__field': flow_return_cond__field, 'flow_return_cond__elem': flow_return_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
