import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}
