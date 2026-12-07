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
