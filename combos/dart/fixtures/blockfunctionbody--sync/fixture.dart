import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_sync_return__call(int v) {
  p('fixture.dart:13:5 giveflow_sync_return__call');
  return v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__call(a);
  sink(r);
}

void flow_sync_return__call() {
  p('fixture.dart:26:6 flow_sync_return__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int giveflow_sync_return__generic(int v) {
  p('fixture.dart:32:5 giveflow_sync_return__generic');
  return v;
}

void flow_sync_return__generic() {
  p('fixture.dart:37:6 flow_sync_return__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__generic(a);
  sink(r);
}

int giveflow_sync_return__file(int v) {
  p('fixture.dart:52:5 giveflow_sync_return__file');
  return v;
}

void flow_sync_return__file() {
  p('fixture.dart:57:6 flow_sync_return__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_sync_return__pkg() {
  p('fixture.dart:63:6 flow_sync_return__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int giveflow_sync_return__closure(int v) {
  p('fixture.dart:69:5 giveflow_sync_return__closure');
  return v;
}

void flow_sync_return__closure() {
  p('fixture.dart:74:6 flow_sync_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__closure(a);
    sink(r);
  };
  ctxCl();
}

int giveflow_sync_return__iface(int v) {
  p('fixture.dart:87:5 giveflow_sync_return__iface');
  return v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_sync_return__iface(a);
    sink(r);
  }
}

void flow_sync_return__iface() {
  p('fixture.dart:106:6 flow_sync_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int giveflow_sync_return__field(int v) {
  p('fixture.dart:113:5 giveflow_sync_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;
}

void flow_sync_return__field() {
  p('fixture.dart:122:6 flow_sync_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__field(a);
  sink(r);
}

int giveflow_sync_return__elem(int v) {
  p('fixture.dart:134:5 giveflow_sync_return__elem');
  return v;
}

void flow_sync_return__elem() {
  p('fixture.dart:139:6 flow_sync_return__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__elem(a);
  sink(r);
}

int givectrl_1__call(int v) {
  p('fixture.dart:150:5 givectrl_1__call');
  return v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__call(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int givectrl_1__generic(int v) {
  p('fixture.dart:169:5 givectrl_1__generic');
  return v;
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:180:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__generic(a);
  sink(r);
}

int givectrl_1__file(int v) {
  p('fixture.dart:189:5 givectrl_1__file');
  return v;
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:200:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int givectrl_1__closure(int v) {
  p('fixture.dart:206:5 givectrl_1__closure');
  return v;
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__closure(a);
    sink(r);
  };
  ctxCl();
}

int givectrl_1__iface(int v) {
  p('fixture.dart:224:5 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__iface(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int givectrl_1__field(int v) {
  p('fixture.dart:250:5 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__field(a);
  sink(r);
}

int givectrl_1__elem(int v) {
  p('fixture.dart:271:5 givectrl_1__elem');
  return v;
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_sync_return__call': flow_sync_return__call, 'flow_sync_return__generic': flow_sync_return__generic, 'flow_sync_return__file': flow_sync_return__file, 'flow_sync_return__pkg': flow_sync_return__pkg, 'flow_sync_return__closure': flow_sync_return__closure, 'flow_sync_return__iface': flow_sync_return__iface, 'flow_sync_return__field': flow_sync_return__field, 'flow_sync_return__elem': flow_sync_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
