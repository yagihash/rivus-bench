import 'package:rivus_bench_rt/rt.dart';

void ctxPkg(int src) {
  p('carrier/carrier.dart:3:6 ctxPkg');
  var x = 20;
  if (d()) {
    x = src;
  }
  sink(x);
}

void ctxPkgCtrl(int src) {
  p('carrier/carrier.dart:12:6 ctxPkgCtrl');
  var x = 20;
  if (d()) {
    x = 10;
  }
  sink(x);
}
