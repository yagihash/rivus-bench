import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:20:6 ctxPkgI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:54:6 ctxPkgSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:71:6 ctxPkgSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}
