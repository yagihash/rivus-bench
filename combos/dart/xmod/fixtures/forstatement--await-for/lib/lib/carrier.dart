import 'package:rivus_bench_rt/rt.dart';

Stream<int> genflow_awaitfor_first__xmod(int a, int b) async* {
  p('lib/lib/carrier.dart:3:13 genflow_awaitfor_first__xmod');
  yield a;
  yield b;
}

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:9:14 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__xmod(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_cond__xmod(int a, int b) async* {
  p('lib/lib/carrier.dart:25:13 genflow_awaitfor_cond__xmod');
  yield a;
  yield b;
}

Future<void> ctxXmodI(int ctxSrc) async {
  p('lib/lib/carrier.dart:31:14 ctxXmodI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__xmod(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genctrl_1__xmod(int a, int b) async* {
  p('lib/lib/carrier.dart:47:13 genctrl_1__xmod');
  yield a;
  yield b;
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:53:14 ctxXmodC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__xmod(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<String> genflow_awaitfor_first_string__xmod(String a, String b) async* {
  p('lib/lib/carrier.dart:69:16 genflow_awaitfor_first_string__xmod');
  yield a;
  yield b;
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:75:14 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__xmod(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genctrl_2__xmod(String a, String b) async* {
  p('lib/lib/carrier.dart:91:16 genctrl_2__xmod');
  yield a;
  yield b;
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:97:14 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__xmod(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}
