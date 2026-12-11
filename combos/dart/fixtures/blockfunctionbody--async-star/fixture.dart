import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__call(int v) async* {
  p('fixture.dart:13:13 giveflow_async_star_yield__call');
  yield v;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__call(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_async_star_yield__call() async {
  p('fixture.dart:29:14 flow_async_star_yield__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Stream<int> giveflow_async_star_yield__generic(int v) async* {
  p('fixture.dart:35:13 giveflow_async_star_yield__generic');
  yield v;
}

Future<void> flow_async_star_yield__generic() async {
  p('fixture.dart:40:14 flow_async_star_yield__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:46:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__generic(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> giveflow_async_star_yield__file(int v) async* {
  p('fixture.dart:58:13 giveflow_async_star_yield__file');
  yield v;
}

Future<void> flow_async_star_yield__file() async {
  p('fixture.dart:63:14 flow_async_star_yield__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_async_star_yield__pkg() async {
  p('fixture.dart:69:14 flow_async_star_yield__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Stream<int> giveflow_async_star_yield__closure(int v) async* {
  p('fixture.dart:75:13 giveflow_async_star_yield__closure');
  yield v;
}

Future<void> flow_async_star_yield__closure() async {
  p('fixture.dart:80:14 flow_async_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:83:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__closure(a)) {
      r = x;
    }
    sink(r);
  };
  await ctxCl();
}

Stream<int> giveflow_async_star_yield__iface(int v) async* {
  p('fixture.dart:96:13 giveflow_async_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:106:16 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_async_star_yield__iface() async {
  p('fixture.dart:118:14 flow_async_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Stream<int> giveflow_async_star_yield__field(int v) async* {
  p('fixture.dart:125:13 giveflow_async_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_async_star_yield__field() async {
  p('fixture.dart:134:14 flow_async_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__field(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> giveflow_async_star_yield__elem(int v) async* {
  p('fixture.dart:149:13 giveflow_async_star_yield__elem');
  yield v;
}

Future<void> flow_async_star_yield__elem() async {
  p('fixture.dart:154:14 flow_async_star_yield__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__elem(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__call(int v) async* {
  p('fixture.dart:168:13 givectrl_1__call');
  yield v;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:173:14 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__call(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:184:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Stream<int> givectrl_1__generic(int v) async* {
  p('fixture.dart:190:13 givectrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:195:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:201:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__file(int v) async* {
  p('fixture.dart:213:13 givectrl_1__file');
  yield v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:218:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:224:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Stream<int> givectrl_1__closure(int v) async* {
  p('fixture.dart:230:13 givectrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:235:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:238:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__closure(a)) {
      r = x;
    }
    sink(r);
  };
  await ctxCl();
}

Stream<int> givectrl_1__iface(int v) async* {
  p('fixture.dart:251:13 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:261:16 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__iface(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:273:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Stream<int> givectrl_1__field(int v) async* {
  p('fixture.dart:280:13 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:289:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__field(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> givectrl_1__elem(int v) async* {
  p('fixture.dart:304:13 givectrl_1__elem');
  yield v;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:309:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__elem(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> giveflow_async_star_yield_string__call(String v) async* {
  p('fixture.dart:323:16 giveflow_async_star_yield_string__call');
  yield v;
}

Future<void> ctxCallSE(String ctxSrc) async {
  p('fixture.dart:328:14 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__call(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_async_star_yield_string__call() async {
  p('fixture.dart:339:14 flow_async_star_yield_string__call');
  final ctxS = sourceString();
  await ctxCallSE(ctxS);
}

Stream<String> giveflow_async_star_yield_string__generic(String v) async* {
  p('fixture.dart:345:16 giveflow_async_star_yield_string__generic');
  yield v;
}

Future<void> flow_async_star_yield_string__generic() async {
  p('fixture.dart:350:14 flow_async_star_yield_string__generic');
  final ctxS = sourceString();
  await ctxGenSE(ctxS);
}

Future<void> ctxGenSE<T extends String>(T ctxP) async {
  p('fixture.dart:356:14 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__generic(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> giveflow_async_star_yield_string__file(String v) async* {
  p('fixture.dart:368:16 giveflow_async_star_yield_string__file');
  yield v;
}

Future<void> flow_async_star_yield_string__file() async {
  p('fixture.dart:373:14 flow_async_star_yield_string__file');
  final ctxS = sourceString();
  await ctxFileSE(ctxS);
}

Future<void> flow_async_star_yield_string__pkg() async {
  p('fixture.dart:379:14 flow_async_star_yield_string__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSE(ctxS);
}

Stream<String> giveflow_async_star_yield_string__closure(String v) async* {
  p('fixture.dart:385:16 giveflow_async_star_yield_string__closure');
  yield v;
}

Future<void> flow_async_star_yield_string__closure() async {
  p('fixture.dart:390:14 flow_async_star_yield_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:393:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in giveflow_async_star_yield_string__closure(a)) {
      r = x;
    }
    sinkString(r);
  };
  await ctxCl();
}

Stream<String> giveflow_async_star_yield_string__iface(String v) async* {
  p('fixture.dart:406:16 giveflow_async_star_yield_string__iface');
  yield v;
}

abstract class CtxRunnerSE {
  Future<void> run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:416:16 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in giveflow_async_star_yield_string__iface(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_async_star_yield_string__iface() async {
  p('fixture.dart:428:14 flow_async_star_yield_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  await ctxR.run(ctxS);
}

Stream<String> giveflow_async_star_yield_string__field(String v) async* {
  p('fixture.dart:435:16 giveflow_async_star_yield_string__field');
  yield v;
}

class CtxBoxSE {
  String f = "";
}

Future<void> flow_async_star_yield_string__field() async {
  p('fixture.dart:444:14 flow_async_star_yield_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__field(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> giveflow_async_star_yield_string__elem(String v) async* {
  p('fixture.dart:459:16 giveflow_async_star_yield_string__elem');
  yield v;
}

Future<void> flow_async_star_yield_string__elem() async {
  p('fixture.dart:464:14 flow_async_star_yield_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__elem(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> givectrl_2__call(String v) async* {
  p('fixture.dart:478:16 givectrl_2__call');
  yield v;
}

Future<void> ctxCallSC(String ctxSrc) async {
  p('fixture.dart:483:14 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__call(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__call() async {
  p('fixture.dart:494:14 ctrl_2__call');
  final ctxS = sourceString();
  await ctxCallSC(ctxS);
}

Stream<String> givectrl_2__generic(String v) async* {
  p('fixture.dart:500:16 givectrl_2__generic');
  yield v;
}

Future<void> ctrl_2__generic() async {
  p('fixture.dart:505:14 ctrl_2__generic');
  final ctxS = sourceString();
  await ctxGenSC(ctxS);
}

Future<void> ctxGenSC<T extends String>(T ctxP) async {
  p('fixture.dart:511:14 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__generic(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> givectrl_2__file(String v) async* {
  p('fixture.dart:523:16 givectrl_2__file');
  yield v;
}

Future<void> ctrl_2__file() async {
  p('fixture.dart:528:14 ctrl_2__file');
  final ctxS = sourceString();
  await ctxFileSC(ctxS);
}

Future<void> ctrl_2__pkg() async {
  p('fixture.dart:534:14 ctrl_2__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSC(ctxS);
}

Stream<String> givectrl_2__closure(String v) async* {
  p('fixture.dart:540:16 givectrl_2__closure');
  yield v;
}

Future<void> ctrl_2__closure() async {
  p('fixture.dart:545:14 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:548:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in givectrl_2__closure(a)) {
      r = x;
    }
    sinkString(r);
  };
  await ctxCl();
}

Stream<String> givectrl_2__iface(String v) async* {
  p('fixture.dart:561:16 givectrl_2__iface');
  yield v;
}

abstract class CtxRunnerSC {
  Future<void> run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:571:16 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in givectrl_2__iface(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__iface() async {
  p('fixture.dart:583:14 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  await ctxR.run(ctxS);
}

Stream<String> givectrl_2__field(String v) async* {
  p('fixture.dart:590:16 givectrl_2__field');
  yield v;
}

class CtxBoxSC {
  String f = "";
}

Future<void> ctrl_2__field() async {
  p('fixture.dart:599:14 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__field(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> givectrl_2__elem(String v) async* {
  p('fixture.dart:614:16 givectrl_2__elem');
  yield v;
}

Future<void> ctrl_2__elem() async {
  p('fixture.dart:619:14 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__elem(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<int> giveflow_async_star_yield__mixin(int v) async* {
  p('fixture.dart:633:13 giveflow_async_star_yield__mixin');
  yield v;
}

mixin CtxMixinE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:639:16 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__mixin(a)) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_async_star_yield__mixin() async {
  p('fixture.dart:653:14 flow_async_star_yield__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  await ctxH.run(ctxS);
}

Stream<int> givectrl_1__mixin(int v) async* {
  p('fixture.dart:660:13 givectrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:666:16 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__mixin(a)) {
      r = x;
    }
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:680:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  await ctxH.run(ctxS);
}

Stream<String> giveflow_async_star_yield_string__mixin(String v) async* {
  p('fixture.dart:687:16 giveflow_async_star_yield_string__mixin');
  yield v;
}

mixin CtxMixinSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:693:16 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    await for (final x in giveflow_async_star_yield_string__mixin(a)) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

Future<void> flow_async_star_yield_string__mixin() async {
  p('fixture.dart:707:14 flow_async_star_yield_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  await ctxH.run(ctxS);
}

Stream<String> givectrl_2__mixin(String v) async* {
  p('fixture.dart:714:16 givectrl_2__mixin');
  yield v;
}

mixin CtxMixinSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:720:16 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    await for (final x in givectrl_2__mixin(a)) {
      r = x;
    }
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

Future<void> ctrl_2__mixin() async {
  p('fixture.dart:734:14 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  await ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__call': flow_async_star_yield__call, 'flow_async_star_yield__generic': flow_async_star_yield__generic, 'flow_async_star_yield__file': flow_async_star_yield__file, 'flow_async_star_yield__pkg': flow_async_star_yield__pkg, 'flow_async_star_yield__closure': flow_async_star_yield__closure, 'flow_async_star_yield__iface': flow_async_star_yield__iface, 'flow_async_star_yield__field': flow_async_star_yield__field, 'flow_async_star_yield__elem': flow_async_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_async_star_yield_string__call': flow_async_star_yield_string__call, 'flow_async_star_yield_string__generic': flow_async_star_yield_string__generic, 'flow_async_star_yield_string__file': flow_async_star_yield_string__file, 'flow_async_star_yield_string__pkg': flow_async_star_yield_string__pkg, 'flow_async_star_yield_string__closure': flow_async_star_yield_string__closure, 'flow_async_star_yield_string__iface': flow_async_star_yield_string__iface, 'flow_async_star_yield_string__field': flow_async_star_yield_string__field, 'flow_async_star_yield_string__elem': flow_async_star_yield_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_async_star_yield__mixin': flow_async_star_yield__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_async_star_yield_string__mixin': flow_async_star_yield_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
