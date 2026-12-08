import 'package:rivus_bench_rt/rt.dart';

Stream<int> genflow_await_for_elem__pkg(int v) async* {
  p('carrier/carrier.dart:3:13 genflow_await_for_elem__pkg');
  yield v;
}

Future<void> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:8:14 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__pkg(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> genctrl_1__pkg(int v) async* {
  p('carrier/carrier.dart:19:13 genctrl_1__pkg');
  yield v;
}

Future<void> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:24:14 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__pkg(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> genflow_await_for_elem_string__pkg(String v) async* {
  p('carrier/carrier.dart:35:16 genflow_await_for_elem_string__pkg');
  yield v;
}

Future<void> ctxPkgSE(String ctxSrc) async {
  p('carrier/carrier.dart:40:14 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string__pkg(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> genctrl_2__pkg(String v) async* {
  p('carrier/carrier.dart:51:16 genctrl_2__pkg');
  yield v;
}

Future<void> ctxPkgSC(String ctxSrc) async {
  p('carrier/carrier.dart:56:14 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in genctrl_2__pkg(a)) {
    r = x;
  }
  sinkString(r);
}
