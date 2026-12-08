import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:5 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}
