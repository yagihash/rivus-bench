import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}
