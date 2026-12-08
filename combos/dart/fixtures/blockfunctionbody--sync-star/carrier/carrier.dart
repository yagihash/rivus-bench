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

Iterable<String> giveflow_sync_star_yield_string__pkg(String v) sync* {
  p('carrier/carrier.dart:37:18 giveflow_sync_star_yield_string__pkg');
  yield v;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = giveflow_sync_star_yield_string__pkg(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__pkg(String v) sync* {
  p('carrier/carrier.dart:54:18 givectrl_2__pkg');
  yield v;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = givectrl_2__pkg(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}
