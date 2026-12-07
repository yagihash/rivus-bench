import 'package:rivus_bench_rt/rt.dart';

Iterable<int> giveflow_sync_star_yield__pkg(int v) sync* {
  p('carrier/carrier.dart:3:15 giveflow_sync_star_yield__pkg');
  yield v;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__pkg(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__pkg(int v) sync* {
  p('carrier/carrier.dart:20:15 givectrl_1__pkg');
  yield v;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:25:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__pkg(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}
