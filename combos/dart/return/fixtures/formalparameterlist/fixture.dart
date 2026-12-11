import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__call(int x, {int q = -5}) {
  p('fixture.dart:13:5 mixflow_list_positional__call');
  return x + q;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__call(a, q: b);
  return r;
}

void flow_list_positional__call() {
  p('fixture.dart:27:6 flow_list_positional__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__generic(int x, {int q = -5}) {
  p('fixture.dart:34:5 mixflow_list_positional__generic');
  return x + q;
}

void flow_list_positional__generic() {
  p('fixture.dart:39:6 flow_list_positional__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__generic(a, q: b);
  return r;
}

int mixflow_list_positional__file(int x, {int q = -5}) {
  p('fixture.dart:56:5 mixflow_list_positional__file');
  return x + q;
}

void flow_list_positional__file() {
  p('fixture.dart:61:6 flow_list_positional__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_list_positional__pkg() {
  p('fixture.dart:68:6 flow_list_positional__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__closure(int x, {int q = -5}) {
  p('fixture.dart:75:5 mixflow_list_positional__closure');
  return x + q;
}

void flow_list_positional__closure() {
  p('fixture.dart:80:6 flow_list_positional__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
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
  p('fixture.dart:95:5 mixflow_list_positional__iface');
  return x + q;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:105:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__iface(a, q: b);
    return r;
  }
}

void flow_list_positional__iface() {
  p('fixture.dart:115:6 flow_list_positional__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int mixflow_list_positional__field(int x, {int q = -5}) {
  p('fixture.dart:123:5 mixflow_list_positional__field');
  return x + q;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:131:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__field(a, q: b);
    this.f = r;
  }
}

void flow_list_positional__field() {
  p('fixture.dart:141:6 flow_list_positional__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int mixflow_list_positional__elem(int x, {int q = -5}) {
  p('fixture.dart:150:5 mixflow_list_positional__elem');
  return x + q;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__elem(a, q: b);
  return <int>[r];
}

void flow_list_positional__elem() {
  p('fixture.dart:164:6 flow_list_positional__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int mixctrl_1__call(int x, {int q = -5}) {
  p('fixture.dart:172:5 mixctrl_1__call');
  return x + q;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:177:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__call(a, q: b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int mixctrl_1__generic(int x, {int q = -5}) {
  p('fixture.dart:193:5 mixctrl_1__generic');
  return x + q;
}

void ctrl_1__generic() {
  p('fixture.dart:198:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__generic(a, q: b);
  return r;
}

int mixctrl_1__file(int x, {int q = -5}) {
  p('fixture.dart:215:5 mixctrl_1__file');
  return x + q;
}

void ctrl_1__file() {
  p('fixture.dart:220:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:227:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int mixctrl_1__closure(int x, {int q = -5}) {
  p('fixture.dart:234:5 mixctrl_1__closure');
  return x + q;
}

void ctrl_1__closure() {
  p('fixture.dart:239:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:242:17 func-lit');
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
  p('fixture.dart:254:5 mixctrl_1__iface');
  return x + q;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:264:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__iface(a, q: b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:274:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int mixctrl_1__field(int x, {int q = -5}) {
  p('fixture.dart:282:5 mixctrl_1__field');
  return x + q;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:290:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__field(a, q: b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:300:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int mixctrl_1__elem(int x, {int q = -5}) {
  p('fixture.dart:309:5 mixctrl_1__elem');
  return x + q;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:314:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__elem(a, q: b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:323:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int mixflow_list_positional__mixin(int x, {int q = -5}) {
  p('fixture.dart:331:5 mixflow_list_positional__mixin');
  return x + q;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:337:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__mixin(a, q: b);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_list_positional__mixin() {
  p('fixture.dart:349:6 flow_list_positional__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int mixctrl_1__mixin(int x, {int q = -5}) {
  p('fixture.dart:357:5 mixctrl_1__mixin');
  return x + q;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:363:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__mixin(a, q: b);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:375:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__call': flow_list_positional__call, 'flow_list_positional__generic': flow_list_positional__generic, 'flow_list_positional__file': flow_list_positional__file, 'flow_list_positional__pkg': flow_list_positional__pkg, 'flow_list_positional__closure': flow_list_positional__closure, 'flow_list_positional__iface': flow_list_positional__iface, 'flow_list_positional__field': flow_list_positional__field, 'flow_list_positional__elem': flow_list_positional__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_list_positional__mixin': flow_list_positional__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
