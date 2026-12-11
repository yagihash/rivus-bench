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

Future<String> giveflow_async_return_string__call(String v) async {
  p('fixture.dart:287:16 giveflow_async_return_string__call');
  return v;
}

Future<void> ctxCallSE(String ctxSrc) async {
  p('fixture.dart:292:14 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__call(a);
  sinkString(r);
}

Future<void> flow_async_return_string__call() async {
  p('fixture.dart:300:14 flow_async_return_string__call');
  final ctxS = sourceString();
  await ctxCallSE(ctxS);
}

Future<String> giveflow_async_return_string__generic(String v) async {
  p('fixture.dart:306:16 giveflow_async_return_string__generic');
  return v;
}

Future<void> flow_async_return_string__generic() async {
  p('fixture.dart:311:14 flow_async_return_string__generic');
  final ctxS = sourceString();
  await ctxGenSE(ctxS);
}

Future<void> ctxGenSE<T extends String>(T ctxP) async {
  p('fixture.dart:317:14 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__generic(a);
  sinkString(r);
}

Future<String> giveflow_async_return_string__file(String v) async {
  p('fixture.dart:326:16 giveflow_async_return_string__file');
  return v;
}

Future<void> flow_async_return_string__file() async {
  p('fixture.dart:331:14 flow_async_return_string__file');
  final ctxS = sourceString();
  await ctxFileSE(ctxS);
}

Future<void> flow_async_return_string__pkg() async {
  p('fixture.dart:337:14 flow_async_return_string__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSE(ctxS);
}

Future<String> giveflow_async_return_string__closure(String v) async {
  p('fixture.dart:343:16 giveflow_async_return_string__closure');
  return v;
}

Future<void> flow_async_return_string__closure() async {
  p('fixture.dart:348:14 flow_async_return_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:351:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = await giveflow_async_return_string__closure(a);
    sinkString(r);
  };
  await ctxCl();
}

Future<String> giveflow_async_return_string__iface(String v) async {
  p('fixture.dart:361:16 giveflow_async_return_string__iface');
  return v;
}

abstract class CtxRunnerSE {
  Future<void> run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:371:16 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = await giveflow_async_return_string__iface(a);
    sinkString(r);
  }
}

Future<void> flow_async_return_string__iface() async {
  p('fixture.dart:380:14 flow_async_return_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  await ctxR.run(ctxS);
}

Future<String> giveflow_async_return_string__field(String v) async {
  p('fixture.dart:387:16 giveflow_async_return_string__field');
  return v;
}

class CtxBoxSE {
  String f = "";
}

Future<void> flow_async_return_string__field() async {
  p('fixture.dart:396:14 flow_async_return_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__field(a);
  sinkString(r);
}

Future<String> giveflow_async_return_string__elem(String v) async {
  p('fixture.dart:408:16 giveflow_async_return_string__elem');
  return v;
}

Future<void> flow_async_return_string__elem() async {
  p('fixture.dart:413:14 flow_async_return_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__elem(a);
  sinkString(r);
}

Future<String> givectrl_2__call(String v) async {
  p('fixture.dart:424:16 givectrl_2__call');
  return v;
}

Future<void> ctxCallSC(String ctxSrc) async {
  p('fixture.dart:429:14 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__call(a);
  sinkString(r);
}

Future<void> ctrl_2__call() async {
  p('fixture.dart:437:14 ctrl_2__call');
  final ctxS = sourceString();
  await ctxCallSC(ctxS);
}

Future<String> givectrl_2__generic(String v) async {
  p('fixture.dart:443:16 givectrl_2__generic');
  return v;
}

Future<void> ctrl_2__generic() async {
  p('fixture.dart:448:14 ctrl_2__generic');
  final ctxS = sourceString();
  await ctxGenSC(ctxS);
}

Future<void> ctxGenSC<T extends String>(T ctxP) async {
  p('fixture.dart:454:14 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__generic(a);
  sinkString(r);
}

Future<String> givectrl_2__file(String v) async {
  p('fixture.dart:463:16 givectrl_2__file');
  return v;
}

Future<void> ctrl_2__file() async {
  p('fixture.dart:468:14 ctrl_2__file');
  final ctxS = sourceString();
  await ctxFileSC(ctxS);
}

Future<void> ctrl_2__pkg() async {
  p('fixture.dart:474:14 ctrl_2__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSC(ctxS);
}

Future<String> givectrl_2__closure(String v) async {
  p('fixture.dart:480:16 givectrl_2__closure');
  return v;
}

Future<void> ctrl_2__closure() async {
  p('fixture.dart:485:14 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:488:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = await givectrl_2__closure(a);
    sinkString(r);
  };
  await ctxCl();
}

Future<String> givectrl_2__iface(String v) async {
  p('fixture.dart:498:16 givectrl_2__iface');
  return v;
}

abstract class CtxRunnerSC {
  Future<void> run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:508:16 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = await givectrl_2__iface(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__iface() async {
  p('fixture.dart:517:14 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  await ctxR.run(ctxS);
}

Future<String> givectrl_2__field(String v) async {
  p('fixture.dart:524:16 givectrl_2__field');
  return v;
}

class CtxBoxSC {
  String f = "";
}

Future<void> ctrl_2__field() async {
  p('fixture.dart:533:14 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__field(a);
  sinkString(r);
}

Future<String> givectrl_2__elem(String v) async {
  p('fixture.dart:545:16 givectrl_2__elem');
  return v;
}

Future<void> ctrl_2__elem() async {
  p('fixture.dart:550:14 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__elem(a);
  sinkString(r);
}

Future<int> giveflow_async_return__mixin(int v) async {
  p('fixture.dart:561:13 giveflow_async_return__mixin');
  return v;
}

mixin CtxMixinE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:567:16 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__mixin(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_async_return__mixin() async {
  p('fixture.dart:578:14 flow_async_return__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  await ctxH.run(ctxS);
}

Future<int> givectrl_1__mixin(int v) async {
  p('fixture.dart:585:13 givectrl_1__mixin');
  return v;
}

mixin CtxMixinC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:591:16 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__mixin(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:602:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  await ctxH.run(ctxS);
}

Future<String> giveflow_async_return_string__mixin(String v) async {
  p('fixture.dart:609:16 giveflow_async_return_string__mixin');
  return v;
}

mixin CtxMixinSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:615:16 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = await giveflow_async_return_string__mixin(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

Future<void> flow_async_return_string__mixin() async {
  p('fixture.dart:626:14 flow_async_return_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  await ctxH.run(ctxS);
}

Future<String> givectrl_2__mixin(String v) async {
  p('fixture.dart:633:16 givectrl_2__mixin');
  return v;
}

mixin CtxMixinSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:639:16 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = await givectrl_2__mixin(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

Future<void> ctrl_2__mixin() async {
  p('fixture.dart:650:14 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  await ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__call': flow_async_return__call, 'flow_async_return__generic': flow_async_return__generic, 'flow_async_return__file': flow_async_return__file, 'flow_async_return__pkg': flow_async_return__pkg, 'flow_async_return__closure': flow_async_return__closure, 'flow_async_return__iface': flow_async_return__iface, 'flow_async_return__field': flow_async_return__field, 'flow_async_return__elem': flow_async_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_async_return_string__call': flow_async_return_string__call, 'flow_async_return_string__generic': flow_async_return_string__generic, 'flow_async_return_string__file': flow_async_return_string__file, 'flow_async_return_string__pkg': flow_async_return_string__pkg, 'flow_async_return_string__closure': flow_async_return_string__closure, 'flow_async_return_string__iface': flow_async_return_string__iface, 'flow_async_return_string__field': flow_async_return_string__field, 'flow_async_return_string__elem': flow_async_return_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_async_return__mixin': flow_async_return__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_async_return_string__mixin': flow_async_return_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
