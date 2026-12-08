import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:25:6 ctxPkgC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:36:6 ctxPkgSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}
