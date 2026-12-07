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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__call(a, q: b);
  sink(r);
}

void flow_list_positional__call() {
  p('fixture.dart:24:6 flow_list_positional__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int mixflow_list_positional__generic(int x, {int q = -5}) {
  p('fixture.dart:30:5 mixflow_list_positional__generic');
  return x + q;
}

void flow_list_positional__generic() {
  p('fixture.dart:35:6 flow_list_positional__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__generic(a, q: b);
  sink(r);
}

int mixflow_list_positional__closure(int x, {int q = -5}) {
  p('fixture.dart:51:5 mixflow_list_positional__closure');
  return x + q;
}

void flow_list_positional__closure() {
  p('fixture.dart:56:6 flow_list_positional__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__closure(a, q: b);
    sink(r);
  };
  ctxCl();
}

int mixflow_list_positional__iface(int x, {int q = -5}) {
  p('fixture.dart:70:5 mixflow_list_positional__iface');
  return x + q;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__iface(a, q: b);
    sink(r);
  }
}

void flow_list_positional__iface() {
  p('fixture.dart:90:6 flow_list_positional__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int mixflow_list_positional__field(int x, {int q = -5}) {
  p('fixture.dart:97:5 mixflow_list_positional__field');
  return x + q;
}

class CtxBoxE {
  int f = 0;
}

void flow_list_positional__field() {
  p('fixture.dart:106:6 flow_list_positional__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__field(a, q: b);
  sink(r);
}

int mixflow_list_positional__elem(int x, {int q = -5}) {
  p('fixture.dart:119:5 mixflow_list_positional__elem');
  return x + q;
}

void flow_list_positional__elem() {
  p('fixture.dart:124:6 flow_list_positional__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__elem(a, q: b);
  sink(r);
}

int mixctrl_1__call(int x, {int q = -5}) {
  p('fixture.dart:136:5 mixctrl_1__call');
  return x + q;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:141:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__call(a, q: b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:150:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int mixctrl_1__generic(int x, {int q = -5}) {
  p('fixture.dart:156:5 mixctrl_1__generic');
  return x + q;
}

void ctrl_1__generic() {
  p('fixture.dart:161:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:167:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__generic(a, q: b);
  sink(r);
}

int mixctrl_1__closure(int x, {int q = -5}) {
  p('fixture.dart:177:5 mixctrl_1__closure');
  return x + q;
}

void ctrl_1__closure() {
  p('fixture.dart:182:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:185:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__closure(a, q: b);
    sink(r);
  };
  ctxCl();
}

int mixctrl_1__iface(int x, {int q = -5}) {
  p('fixture.dart:196:5 mixctrl_1__iface');
  return x + q;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__iface(a, q: b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:216:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int mixctrl_1__field(int x, {int q = -5}) {
  p('fixture.dart:223:5 mixctrl_1__field');
  return x + q;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:232:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__field(a, q: b);
  sink(r);
}

int mixctrl_1__elem(int x, {int q = -5}) {
  p('fixture.dart:245:5 mixctrl_1__elem');
  return x + q;
}

void ctrl_1__elem() {
  p('fixture.dart:250:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__elem(a, q: b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__call': flow_list_positional__call, 'flow_list_positional__generic': flow_list_positional__generic, 'flow_list_positional__closure': flow_list_positional__closure, 'flow_list_positional__iface': flow_list_positional__iface, 'flow_list_positional__field': flow_list_positional__field, 'flow_list_positional__elem': flow_list_positional__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
