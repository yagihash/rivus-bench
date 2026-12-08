import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__call(int x, {int q = -5}) {
  p('fixture.dart:10:5 mixflow_list_positional__call');
  return x + q;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__call(a, q: b);
  return r;
}

void flow_list_positional__call() {
  p('fixture.dart:24:6 flow_list_positional__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__generic(int x, {int q = -5}) {
  p('fixture.dart:31:5 mixflow_list_positional__generic');
  return x + q;
}

void flow_list_positional__generic() {
  p('fixture.dart:36:6 flow_list_positional__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__generic(a, q: b);
  return r;
}

int mixflow_list_positional__closure(int x, {int q = -5}) {
  p('fixture.dart:53:5 mixflow_list_positional__closure');
  return x + q;
}

void flow_list_positional__closure() {
  p('fixture.dart:58:6 flow_list_positional__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__closure(a, q: b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int mixflow_list_positional__iface(int x, {int q = -5}) {
  p('fixture.dart:73:5 mixflow_list_positional__iface');
  return x + q;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:83:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__iface(a, q: b);
    return r;
  }
}

void flow_list_positional__iface() {
  p('fixture.dart:93:6 flow_list_positional__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int mixflow_list_positional__field(int x, {int q = -5}) {
  p('fixture.dart:101:5 mixflow_list_positional__field');
  return x + q;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__field(a, q: b);
    this.f = r;
  }
}

void flow_list_positional__field() {
  p('fixture.dart:119:6 flow_list_positional__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int mixflow_list_positional__elem(int x, {int q = -5}) {
  p('fixture.dart:128:5 mixflow_list_positional__elem');
  return x + q;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:133:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__elem(a, q: b);
  return <int>[r];
}

void flow_list_positional__elem() {
  p('fixture.dart:142:6 flow_list_positional__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int mixctrl_1__call(int x, {int q = -5}) {
  p('fixture.dart:150:5 mixctrl_1__call');
  return x + q;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__call(a, q: b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int mixctrl_1__generic(int x, {int q = -5}) {
  p('fixture.dart:171:5 mixctrl_1__generic');
  return x + q;
}

void ctrl_1__generic() {
  p('fixture.dart:176:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:183:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__generic(a, q: b);
  return r;
}

int mixctrl_1__closure(int x, {int q = -5}) {
  p('fixture.dart:193:5 mixctrl_1__closure');
  return x + q;
}

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__closure(a, q: b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int mixctrl_1__iface(int x, {int q = -5}) {
  p('fixture.dart:213:5 mixctrl_1__iface');
  return x + q;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:223:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__iface(a, q: b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int mixctrl_1__field(int x, {int q = -5}) {
  p('fixture.dart:241:5 mixctrl_1__field');
  return x + q;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:249:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__field(a, q: b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int mixctrl_1__elem(int x, {int q = -5}) {
  p('fixture.dart:268:5 mixctrl_1__elem');
  return x + q;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:273:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__elem(a, q: b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__call': flow_list_positional__call, 'flow_list_positional__generic': flow_list_positional__generic, 'flow_list_positional__closure': flow_list_positional__closure, 'flow_list_positional__iface': flow_list_positional__iface, 'flow_list_positional__field': flow_list_positional__field, 'flow_list_positional__elem': flow_list_positional__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
