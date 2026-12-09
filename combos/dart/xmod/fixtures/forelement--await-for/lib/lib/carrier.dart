import 'package:rivus_bench_rt/rt.dart';

Stream<int> genvflow_await_for_elem__xmod(int v) async* {
  p('lib/lib/carrier.dart:3:13 genvflow_await_for_elem__xmod');
  yield v;
}

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:8:14 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__xmod(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1__xmod(int v) async* {
  p('lib/lib/carrier.dart:16:13 genvctrl_1__xmod');
  yield v;
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:21:14 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__xmod(a)) x];
  sink(l[0]);
}

Stream<String> genvflow_await_for_elem_string__xmod(String v) async* {
  p('lib/lib/carrier.dart:29:16 genvflow_await_for_elem_string__xmod');
  yield v;
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:34:14 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__xmod(a)) x];
  sinkString(l[0]);
}

Stream<String> genvctrl_2__xmod(String v) async* {
  p('lib/lib/carrier.dart:42:16 genvctrl_2__xmod');
  yield v;
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:47:14 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__xmod(a)) x];
  sinkString(l[0]);
}
