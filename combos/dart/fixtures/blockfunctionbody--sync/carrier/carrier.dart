import 'package:rivus_bench_rt/rt.dart';

int giveflow_sync_return__pkg(int v) {
  p('carrier/carrier.dart:3:5 giveflow_sync_return__pkg');
  return v;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__pkg(a);
  sink(r);
}

int givectrl_1__pkg(int v) {
  p('carrier/carrier.dart:16:5 givectrl_1__pkg');
  return v;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__pkg(a);
  sink(r);
}

String giveflow_sync_return_string__pkg(String v) {
  p('carrier/carrier.dart:29:8 giveflow_sync_return_string__pkg');
  return v;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_sync_return_string__pkg(a);
  sinkString(r);
}

String givectrl_2__pkg(String v) {
  p('carrier/carrier.dart:42:8 givectrl_2__pkg');
  return v;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__pkg(a);
  sinkString(r);
}
