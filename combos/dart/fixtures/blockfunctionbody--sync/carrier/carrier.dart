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
