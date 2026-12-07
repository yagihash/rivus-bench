import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}
