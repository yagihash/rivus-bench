import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}
