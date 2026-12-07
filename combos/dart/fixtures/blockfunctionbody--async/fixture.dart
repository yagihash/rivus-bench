import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return__call(int v) async {
  p('fixture.dart:13:13 giveflow_async_return__call');
  return v;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__call(a);
  sink(r);
}

Future<void> flow_async_return__call() async {
  p('fixture.dart:26:14 flow_async_return__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Future<int> giveflow_async_return__generic(int v) async {
  p('fixture.dart:32:13 giveflow_async_return__generic');
  return v;
}

Future<void> flow_async_return__generic() async {
  p('fixture.dart:37:14 flow_async_return__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:43:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__generic(a);
  sink(r);
}

Future<int> giveflow_async_return__file(int v) async {
  p('fixture.dart:52:13 giveflow_async_return__file');
  return v;
}

Future<void> flow_async_return__file() async {
  p('fixture.dart:57:14 flow_async_return__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_async_return__pkg() async {
  p('fixture.dart:63:14 flow_async_return__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Future<int> giveflow_async_return__closure(int v) async {
  p('fixture.dart:69:13 giveflow_async_return__closure');
  return v;
}

Future<void> flow_async_return__closure() async {
  p('fixture.dart:74:14 flow_async_return__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__closure(a);
    sink(r);
  };
  await ctxCl();
}

Future<int> giveflow_async_return__iface(int v) async {
  p('fixture.dart:87:13 giveflow_async_return__iface');
  return v;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:97:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__iface(a);
    sink(r);
  }
}

Future<void> flow_async_return__iface() async {
  p('fixture.dart:106:14 flow_async_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Future<int> giveflow_async_return__field(int v) async {
  p('fixture.dart:113:13 giveflow_async_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_async_return__field() async {
  p('fixture.dart:122:14 flow_async_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__field(a);
  sink(r);
}

Future<int> giveflow_async_return__elem(int v) async {
  p('fixture.dart:134:13 giveflow_async_return__elem');
  return v;
}

Future<void> flow_async_return__elem() async {
  p('fixture.dart:139:14 flow_async_return__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__elem(a);
  sink(r);
}

Future<int> givectrl_1__call(int v) async {
  p('fixture.dart:150:13 givectrl_1__call');
  return v;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__call(a);
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:163:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Future<int> givectrl_1__generic(int v) async {
  p('fixture.dart:169:13 givectrl_1__generic');
  return v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:174:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:180:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__generic(a);
  sink(r);
}

Future<int> givectrl_1__file(int v) async {
  p('fixture.dart:189:13 givectrl_1__file');
  return v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:194:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:200:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Future<int> givectrl_1__closure(int v) async {
  p('fixture.dart:206:13 givectrl_1__closure');
  return v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:211:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__closure(a);
    sink(r);
  };
  await ctxCl();
}

Future<int> givectrl_1__iface(int v) async {
  p('fixture.dart:224:13 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:234:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__iface(a);
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:243:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Future<int> givectrl_1__field(int v) async {
  p('fixture.dart:250:13 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:259:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__field(a);
  sink(r);
}

Future<int> givectrl_1__elem(int v) async {
  p('fixture.dart:271:13 givectrl_1__elem');
  return v;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:276:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__elem(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__call': flow_async_return__call, 'flow_async_return__generic': flow_async_return__generic, 'flow_async_return__file': flow_async_return__file, 'flow_async_return__pkg': flow_async_return__pkg, 'flow_async_return__closure': flow_async_return__closure, 'flow_async_return__iface': flow_async_return__iface, 'flow_async_return__field': flow_async_return__field, 'flow_async_return__elem': flow_async_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
