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
  for (final x in giveflow_sync_star_yield__pkg(a)) {
    r = x;
  }
  sink(r);
}

Iterable<int> givectrl_1__pkg(int v) sync* {
  p('carrier/carrier.dart:19:15 givectrl_1__pkg');
  yield v;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:24:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__pkg(a)) {
    r = x;
  }
  sink(r);
}

Iterable<String> giveflow_sync_star_yield_string__pkg(String v) sync* {
  p('carrier/carrier.dart:35:18 giveflow_sync_star_yield_string__pkg');
  yield v;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__pkg(a)) {
    r = x;
  }
  sinkString(r);
}

Iterable<String> givectrl_2__pkg(String v) sync* {
  p('carrier/carrier.dart:51:18 givectrl_2__pkg');
  yield v;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:56:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__pkg(a)) {
    r = x;
  }
  sinkString(r);
}
