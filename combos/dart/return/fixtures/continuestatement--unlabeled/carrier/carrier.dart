import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:17:5 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:5 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}
