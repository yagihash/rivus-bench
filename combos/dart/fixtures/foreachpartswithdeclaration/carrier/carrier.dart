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
