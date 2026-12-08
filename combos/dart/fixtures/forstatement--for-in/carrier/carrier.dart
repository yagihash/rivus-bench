import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:45:6 ctxPkgSE');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [ctxSrc, "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSC');
  final c = 30;
  final u = ctxSrc;
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}
