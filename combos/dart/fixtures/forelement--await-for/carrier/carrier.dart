import 'package:rivus_bench_rt/rt.dart';

Stream<int> genvflow_await_for_elem__pkg(int v) async* {
  p('carrier/carrier.dart:3:13 genvflow_await_for_elem__pkg');
  yield v;
}

Future<void> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:8:14 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__pkg(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1__pkg(int v) async* {
  p('carrier/carrier.dart:16:13 genvctrl_1__pkg');
  yield v;
}

Future<void> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:21:14 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__pkg(a)) x];
  sink(l[0]);
}
