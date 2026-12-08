import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:45:6 ctxPkgSE');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSC');
  String x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}
