import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}
