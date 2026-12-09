import 'package:rivus_bench_rt/rt.dart';

Stream<int> genflow_await_for_elem__xmod(int v) async* {
  p('lib/lib/carrier.dart:3:13 genflow_await_for_elem__xmod');
  yield v;
}

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:8:14 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__xmod(a)) {
    r = x;
  }
  sink(r);
}

Stream<int> genctrl_1__xmod(int v) async* {
  p('lib/lib/carrier.dart:19:13 genctrl_1__xmod');
  yield v;
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:24:14 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__xmod(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> genflow_await_for_elem_string__xmod(String v) async* {
  p('lib/lib/carrier.dart:35:16 genflow_await_for_elem_string__xmod');
  yield v;
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:40:14 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string__xmod(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<String> genctrl_2__xmod(String v) async* {
  p('lib/lib/carrier.dart:51:16 genctrl_2__xmod');
  yield v;
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:56:14 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in genctrl_2__xmod(a)) {
    r = x;
  }
  sinkString(r);
}
