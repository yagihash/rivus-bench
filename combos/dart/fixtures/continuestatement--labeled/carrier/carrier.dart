import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}
