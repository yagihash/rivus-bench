import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:13:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__call() async {
  p('fixture.dart:21:14 flow_await_future_value__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Future<void> flow_await_future_value__generic() async {
  p('fixture.dart:27:14 flow_await_future_value__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:33:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__file() async {
  p('fixture.dart:42:14 flow_await_future_value__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_await_future_value__pkg() async {
  p('fixture.dart:48:14 flow_await_future_value__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Future<void> flow_await_future_value__closure() async {
  p('fixture.dart:54:14 flow_await_future_value__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  };
  await ctxCl();
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:72:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> flow_await_future_value__iface() async {
  p('fixture.dart:81:14 flow_await_future_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_await_future_value__field() async {
  p('fixture.dart:92:14 flow_await_future_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> flow_await_future_value__elem() async {
  p('fixture.dart:104:14 flow_await_future_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:123:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:129:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:135:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:144:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:150:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:156:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:159:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  };
  await ctxCl();
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:174:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:183:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:194:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:206:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxCallSE(String ctxSrc) async {
  p('fixture.dart:217:14 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> flow_await_future_value_string__call() async {
  p('fixture.dart:225:14 flow_await_future_value_string__call');
  final ctxS = sourceString();
  await ctxCallSE(ctxS);
}

Future<void> flow_await_future_value_string__generic() async {
  p('fixture.dart:231:14 flow_await_future_value_string__generic');
  final ctxS = sourceString();
  await ctxGenSE(ctxS);
}

Future<void> ctxGenSE<T extends String>(T ctxP) async {
  p('fixture.dart:237:14 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> flow_await_future_value_string__file() async {
  p('fixture.dart:246:14 flow_await_future_value_string__file');
  final ctxS = sourceString();
  await ctxFileSE(ctxS);
}

Future<void> flow_await_future_value_string__pkg() async {
  p('fixture.dart:252:14 flow_await_future_value_string__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSE(ctxS);
}

Future<void> flow_await_future_value_string__closure() async {
  p('fixture.dart:258:14 flow_await_future_value_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:261:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = await Future<String>.value(a);
    sinkString(r);
  };
  await ctxCl();
}

abstract class CtxRunnerSE {
  Future<void> run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:276:16 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

Future<void> flow_await_future_value_string__iface() async {
  p('fixture.dart:285:14 flow_await_future_value_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  await ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

Future<void> flow_await_future_value_string__field() async {
  p('fixture.dart:296:14 flow_await_future_value_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> flow_await_future_value_string__elem() async {
  p('fixture.dart:308:14 flow_await_future_value_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctxCallSC(String ctxSrc) async {
  p('fixture.dart:319:14 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_2__call() async {
  p('fixture.dart:327:14 ctrl_2__call');
  final ctxS = sourceString();
  await ctxCallSC(ctxS);
}

Future<void> ctrl_2__generic() async {
  p('fixture.dart:333:14 ctrl_2__generic');
  final ctxS = sourceString();
  await ctxGenSC(ctxS);
}

Future<void> ctxGenSC<T extends String>(T ctxP) async {
  p('fixture.dart:339:14 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_2__file() async {
  p('fixture.dart:348:14 ctrl_2__file');
  final ctxS = sourceString();
  await ctxFileSC(ctxS);
}

Future<void> ctrl_2__pkg() async {
  p('fixture.dart:354:14 ctrl_2__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSC(ctxS);
}

Future<void> ctrl_2__closure() async {
  p('fixture.dart:360:14 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:363:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = await Future<String>.value(a);
    sinkString(r);
  };
  await ctxCl();
}

abstract class CtxRunnerSC {
  Future<void> run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:378:16 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__iface() async {
  p('fixture.dart:387:14 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  await ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

Future<void> ctrl_2__field() async {
  p('fixture.dart:398:14 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctrl_2__elem() async {
  p('fixture.dart:410:14 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

mixin CtxMixinE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:422:16 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_await_future_value__mixin() async {
  p('fixture.dart:433:14 flow_await_future_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  await ctxH.run(ctxS);
}

mixin CtxMixinC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:441:16 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:452:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  await ctxH.run(ctxS);
}

mixin CtxMixinSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:460:16 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

Future<void> flow_await_future_value_string__mixin() async {
  p('fixture.dart:471:14 flow_await_future_value_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  await ctxH.run(ctxS);
}

mixin CtxMixinSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:479:16 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = await Future<String>.value(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

Future<void> ctrl_2__mixin() async {
  p('fixture.dart:490:14 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  await ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__call': flow_await_future_value__call, 'flow_await_future_value__generic': flow_await_future_value__generic, 'flow_await_future_value__file': flow_await_future_value__file, 'flow_await_future_value__pkg': flow_await_future_value__pkg, 'flow_await_future_value__closure': flow_await_future_value__closure, 'flow_await_future_value__iface': flow_await_future_value__iface, 'flow_await_future_value__field': flow_await_future_value__field, 'flow_await_future_value__elem': flow_await_future_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_await_future_value_string__call': flow_await_future_value_string__call, 'flow_await_future_value_string__generic': flow_await_future_value_string__generic, 'flow_await_future_value_string__file': flow_await_future_value_string__file, 'flow_await_future_value_string__pkg': flow_await_future_value_string__pkg, 'flow_await_future_value_string__closure': flow_await_future_value_string__closure, 'flow_await_future_value_string__iface': flow_await_future_value_string__iface, 'flow_await_future_value_string__field': flow_await_future_value_string__field, 'flow_await_future_value_string__elem': flow_await_future_value_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_await_future_value__mixin': flow_await_future_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_await_future_value_string__mixin': flow_await_future_value_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
