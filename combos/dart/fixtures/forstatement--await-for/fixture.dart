import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__call(int a, int b) async* {
  p('fixture.dart:13:13 genflow_awaitfor_first__call');
  yield a;
  yield b;
}

Future<void> ctxCallE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__call() async {
  p('fixture.dart:35:14 flow_awaitfor_first__call');
  final ctxS = source();
  await ctxCallE(ctxS);
}

Stream<int> genflow_awaitfor_first__generic(int a, int b) async* {
  p('fixture.dart:41:13 genflow_awaitfor_first__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__generic() async {
  p('fixture.dart:47:14 flow_awaitfor_first__generic');
  final ctxS = source();
  await ctxGenE(ctxS);
}

Future<void> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:53:14 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_first__file(int a, int b) async* {
  p('fixture.dart:70:13 genflow_awaitfor_first__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__file() async {
  p('fixture.dart:76:14 flow_awaitfor_first__file');
  final ctxS = source();
  await ctxFileE(ctxS);
}

Future<void> flow_awaitfor_first__pkg() async {
  p('fixture.dart:82:14 flow_awaitfor_first__pkg');
  final ctxS = source();
  await carrier.ctxPkgE(ctxS);
}

Stream<int> genflow_awaitfor_first__closure(int a, int b) async* {
  p('fixture.dart:88:13 genflow_awaitfor_first__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__closure() async {
  p('fixture.dart:94:14 flow_awaitfor_first__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  };
  await ctxCl();
}

Stream<int> genflow_awaitfor_first__iface(int a, int b) async* {
  p('fixture.dart:115:13 genflow_awaitfor_first__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerE {
  Future<void> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:126:16 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> flow_awaitfor_first__iface() async {
  p('fixture.dart:143:14 flow_awaitfor_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  await ctxR.run(ctxS);
}

Stream<int> genflow_awaitfor_first__field(int a, int b) async* {
  p('fixture.dart:150:13 genflow_awaitfor_first__field');
  yield a;
  yield b;
}

class CtxBoxE {
  int f = 0;
}

Future<void> flow_awaitfor_first__field() async {
  p('fixture.dart:160:14 flow_awaitfor_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__field(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_first__elem(int a, int b) async* {
  p('fixture.dart:180:13 genflow_awaitfor_first__elem');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__elem() async {
  p('fixture.dart:186:14 flow_awaitfor_first__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_cond__call(int a, int b) async* {
  p('fixture.dart:205:13 genflow_awaitfor_cond__call');
  yield a;
  yield b;
}

Future<void> ctxCallI(int ctxSrc) async {
  p('fixture.dart:211:14 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__call() async {
  p('fixture.dart:227:14 flow_awaitfor_cond__call');
  final ctxS = source();
  await ctxCallI(ctxS);
}

Stream<int> genflow_awaitfor_cond__generic(int a, int b) async* {
  p('fixture.dart:233:13 genflow_awaitfor_cond__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__generic() async {
  p('fixture.dart:239:14 flow_awaitfor_cond__generic');
  final ctxS = source();
  await ctxGenI(ctxS);
}

Future<void> ctxGenI<T extends int>(T ctxP) async {
  p('fixture.dart:245:14 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_cond__file(int a, int b) async* {
  p('fixture.dart:262:13 genflow_awaitfor_cond__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__file() async {
  p('fixture.dart:268:14 flow_awaitfor_cond__file');
  final ctxS = source();
  await ctxFileI(ctxS);
}

Future<void> flow_awaitfor_cond__pkg() async {
  p('fixture.dart:274:14 flow_awaitfor_cond__pkg');
  final ctxS = source();
  await carrier.ctxPkgI(ctxS);
}

Stream<int> genflow_awaitfor_cond__closure(int a, int b) async* {
  p('fixture.dart:280:13 genflow_awaitfor_cond__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__closure() async {
  p('fixture.dart:286:14 flow_awaitfor_cond__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:289:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  };
  await ctxCl();
}

Stream<int> genflow_awaitfor_cond__iface(int a, int b) async* {
  p('fixture.dart:307:13 genflow_awaitfor_cond__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerI {
  Future<void> run(int src);
}

class CtxImplI implements CtxRunnerI {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:318:16 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> flow_awaitfor_cond__iface() async {
  p('fixture.dart:335:14 flow_awaitfor_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  await ctxR.run(ctxS);
}

Stream<int> genflow_awaitfor_cond__field(int a, int b) async* {
  p('fixture.dart:342:13 genflow_awaitfor_cond__field');
  yield a;
  yield b;
}

class CtxBoxI {
  int f = 0;
}

Future<void> flow_awaitfor_cond__field() async {
  p('fixture.dart:352:14 flow_awaitfor_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__field(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_cond__elem(int a, int b) async* {
  p('fixture.dart:372:13 genflow_awaitfor_cond__elem');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__elem() async {
  p('fixture.dart:378:14 flow_awaitfor_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genctrl_1__call(int a, int b) async* {
  p('fixture.dart:397:13 genctrl_1__call');
  yield a;
  yield b;
}

Future<void> ctxCallC(int ctxSrc) async {
  p('fixture.dart:403:14 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:419:14 ctrl_1__call');
  final ctxS = source();
  await ctxCallC(ctxS);
}

Stream<int> genctrl_1__generic(int a, int b) async* {
  p('fixture.dart:425:13 genctrl_1__generic');
  yield a;
  yield b;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:431:14 ctrl_1__generic');
  final ctxS = source();
  await ctxGenC(ctxS);
}

Future<void> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:437:14 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genctrl_1__file(int a, int b) async* {
  p('fixture.dart:454:13 genctrl_1__file');
  yield a;
  yield b;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:460:14 ctrl_1__file');
  final ctxS = source();
  await ctxFileC(ctxS);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:466:14 ctrl_1__pkg');
  final ctxS = source();
  await carrier.ctxPkgC(ctxS);
}

Stream<int> genctrl_1__closure(int a, int b) async* {
  p('fixture.dart:472:13 genctrl_1__closure');
  yield a;
  yield b;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:478:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:481:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  };
  await ctxCl();
}

Stream<int> genctrl_1__iface(int a, int b) async* {
  p('fixture.dart:499:13 genctrl_1__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerC {
  Future<void> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:510:16 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:527:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  await ctxR.run(ctxS);
}

Stream<int> genctrl_1__field(int a, int b) async* {
  p('fixture.dart:534:13 genctrl_1__field');
  yield a;
  yield b;
}

class CtxBoxC {
  int f = 0;
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:544:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__field(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genctrl_1__elem(int a, int b) async* {
  p('fixture.dart:564:13 genctrl_1__elem');
  yield a;
  yield b;
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:570:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<String> genflow_awaitfor_first_string__call(String a, String b) async* {
  p('fixture.dart:589:16 genflow_awaitfor_first_string__call');
  yield a;
  yield b;
}

Future<void> ctxCallSE(String ctxSrc) async {
  p('fixture.dart:595:14 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__call() async {
  p('fixture.dart:611:14 flow_awaitfor_first_string__call');
  final ctxS = sourceString();
  await ctxCallSE(ctxS);
}

Stream<String> genflow_awaitfor_first_string__generic(String a, String b) async* {
  p('fixture.dart:617:16 genflow_awaitfor_first_string__generic');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__generic() async {
  p('fixture.dart:623:14 flow_awaitfor_first_string__generic');
  final ctxS = sourceString();
  await ctxGenSE(ctxS);
}

Future<void> ctxGenSE<T extends String>(T ctxP) async {
  p('fixture.dart:629:14 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genflow_awaitfor_first_string__file(String a, String b) async* {
  p('fixture.dart:646:16 genflow_awaitfor_first_string__file');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__file() async {
  p('fixture.dart:652:14 flow_awaitfor_first_string__file');
  final ctxS = sourceString();
  await ctxFileSE(ctxS);
}

Future<void> flow_awaitfor_first_string__pkg() async {
  p('fixture.dart:658:14 flow_awaitfor_first_string__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSE(ctxS);
}

Stream<String> genflow_awaitfor_first_string__closure(String a, String b) async* {
  p('fixture.dart:664:16 genflow_awaitfor_first_string__closure');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__closure() async {
  p('fixture.dart:670:14 flow_awaitfor_first_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:673:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  };
  await ctxCl();
}

Stream<String> genflow_awaitfor_first_string__iface(String a, String b) async* {
  p('fixture.dart:691:16 genflow_awaitfor_first_string__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerSE {
  Future<void> run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:702:16 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> flow_awaitfor_first_string__iface() async {
  p('fixture.dart:719:14 flow_awaitfor_first_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  await ctxR.run(ctxS);
}

Stream<String> genflow_awaitfor_first_string__field(String a, String b) async* {
  p('fixture.dart:726:16 genflow_awaitfor_first_string__field');
  yield a;
  yield b;
}

class CtxBoxSE {
  String f = "";
}

Future<void> flow_awaitfor_first_string__field() async {
  p('fixture.dart:736:14 flow_awaitfor_first_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__field(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genflow_awaitfor_first_string__elem(String a, String b) async* {
  p('fixture.dart:756:16 genflow_awaitfor_first_string__elem');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__elem() async {
  p('fixture.dart:762:14 flow_awaitfor_first_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genctrl_2__call(String a, String b) async* {
  p('fixture.dart:781:16 genctrl_2__call');
  yield a;
  yield b;
}

Future<void> ctxCallSC(String ctxSrc) async {
  p('fixture.dart:787:14 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__call(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__call() async {
  p('fixture.dart:803:14 ctrl_2__call');
  final ctxS = sourceString();
  await ctxCallSC(ctxS);
}

Stream<String> genctrl_2__generic(String a, String b) async* {
  p('fixture.dart:809:16 genctrl_2__generic');
  yield a;
  yield b;
}

Future<void> ctrl_2__generic() async {
  p('fixture.dart:815:14 ctrl_2__generic');
  final ctxS = sourceString();
  await ctxGenSC(ctxS);
}

Future<void> ctxGenSC<T extends String>(T ctxP) async {
  p('fixture.dart:821:14 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__generic(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genctrl_2__file(String a, String b) async* {
  p('fixture.dart:838:16 genctrl_2__file');
  yield a;
  yield b;
}

Future<void> ctrl_2__file() async {
  p('fixture.dart:844:14 ctrl_2__file');
  final ctxS = sourceString();
  await ctxFileSC(ctxS);
}

Future<void> ctrl_2__pkg() async {
  p('fixture.dart:850:14 ctrl_2__pkg');
  final ctxS = sourceString();
  await carrier.ctxPkgSC(ctxS);
}

Stream<String> genctrl_2__closure(String a, String b) async* {
  p('fixture.dart:856:16 genctrl_2__closure');
  yield a;
  yield b;
}

Future<void> ctrl_2__closure() async {
  p('fixture.dart:862:14 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () async {
    p('fixture.dart:865:17 func-lit');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__closure(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  };
  await ctxCl();
}

Stream<String> genctrl_2__iface(String a, String b) async* {
  p('fixture.dart:883:16 genctrl_2__iface');
  yield a;
  yield b;
}

abstract class CtxRunnerSC {
  Future<void> run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:894:16 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__iface(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__iface() async {
  p('fixture.dart:911:14 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  await ctxR.run(ctxS);
}

Stream<String> genctrl_2__field(String a, String b) async* {
  p('fixture.dart:918:16 genctrl_2__field');
  yield a;
  yield b;
}

class CtxBoxSC {
  String f = "";
}

Future<void> ctrl_2__field() async {
  p('fixture.dart:928:14 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__field(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genctrl_2__elem(String a, String b) async* {
  p('fixture.dart:948:16 genctrl_2__elem');
  yield a;
  yield b;
}

Future<void> ctrl_2__elem() async {
  p('fixture.dart:954:14 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__elem(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<int> genflow_awaitfor_first__mixin(int a, int b) async* {
  p('fixture.dart:973:13 genflow_awaitfor_first__mixin');
  yield a;
  yield b;
}

mixin CtxMixinE {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:980:16 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_awaitfor_first__mixin() async {
  p('fixture.dart:999:14 flow_awaitfor_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  await ctxH.run(ctxS);
}

Stream<int> genflow_awaitfor_cond__mixin(int a, int b) async* {
  p('fixture.dart:1006:13 genflow_awaitfor_cond__mixin');
  yield a;
  yield b;
}

mixin CtxMixinI {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:1013:16 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

Future<void> flow_awaitfor_cond__mixin() async {
  p('fixture.dart:1032:14 flow_awaitfor_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  await ctxH.run(ctxS);
}

Stream<int> genctrl_1__mixin(int a, int b) async* {
  p('fixture.dart:1039:13 genctrl_1__mixin');
  yield a;
  yield b;
}

mixin CtxMixinC {
  Future<void> run(int ctxSrc) async {
    p('fixture.dart:1046:16 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:1065:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  await ctxH.run(ctxS);
}

Stream<String> genflow_awaitfor_first_string__mixin(String a, String b) async* {
  p('fixture.dart:1072:16 genflow_awaitfor_first_string__mixin');
  yield a;
  yield b;
}

mixin CtxMixinSE {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:1079:16 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

Future<void> flow_awaitfor_first_string__mixin() async {
  p('fixture.dart:1098:14 flow_awaitfor_first_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  await ctxH.run(ctxS);
}

Stream<String> genctrl_2__mixin(String a, String b) async* {
  p('fixture.dart:1105:16 genctrl_2__mixin');
  yield a;
  yield b;
}

mixin CtxMixinSC {
  Future<void> run(String ctxSrc) async {
    p('fixture.dart:1112:16 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__mixin(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

Future<void> ctrl_2__mixin() async {
  p('fixture.dart:1131:14 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  await ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__call': flow_awaitfor_first__call, 'flow_awaitfor_first__generic': flow_awaitfor_first__generic, 'flow_awaitfor_first__file': flow_awaitfor_first__file, 'flow_awaitfor_first__pkg': flow_awaitfor_first__pkg, 'flow_awaitfor_first__closure': flow_awaitfor_first__closure, 'flow_awaitfor_first__iface': flow_awaitfor_first__iface, 'flow_awaitfor_first__field': flow_awaitfor_first__field, 'flow_awaitfor_first__elem': flow_awaitfor_first__elem, 'flow_awaitfor_cond__call': flow_awaitfor_cond__call, 'flow_awaitfor_cond__generic': flow_awaitfor_cond__generic, 'flow_awaitfor_cond__file': flow_awaitfor_cond__file, 'flow_awaitfor_cond__pkg': flow_awaitfor_cond__pkg, 'flow_awaitfor_cond__closure': flow_awaitfor_cond__closure, 'flow_awaitfor_cond__iface': flow_awaitfor_cond__iface, 'flow_awaitfor_cond__field': flow_awaitfor_cond__field, 'flow_awaitfor_cond__elem': flow_awaitfor_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_awaitfor_first_string__call': flow_awaitfor_first_string__call, 'flow_awaitfor_first_string__generic': flow_awaitfor_first_string__generic, 'flow_awaitfor_first_string__file': flow_awaitfor_first_string__file, 'flow_awaitfor_first_string__pkg': flow_awaitfor_first_string__pkg, 'flow_awaitfor_first_string__closure': flow_awaitfor_first_string__closure, 'flow_awaitfor_first_string__iface': flow_awaitfor_first_string__iface, 'flow_awaitfor_first_string__field': flow_awaitfor_first_string__field, 'flow_awaitfor_first_string__elem': flow_awaitfor_first_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_awaitfor_first__mixin': flow_awaitfor_first__mixin, 'flow_awaitfor_cond__mixin': flow_awaitfor_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_awaitfor_first_string__mixin': flow_awaitfor_first_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
