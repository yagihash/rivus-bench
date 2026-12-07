import 'package:rivus_bench_rt/rt.dart';

T sameg<T>(T v) {
  p('carrier/carrier.dart:3:3 sameg');
  return v;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}
