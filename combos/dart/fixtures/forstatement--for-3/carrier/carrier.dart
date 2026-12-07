import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:25:6 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}
