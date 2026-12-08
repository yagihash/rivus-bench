import 'package:rivus_bench_rt/rt.dart';

T sameg<T>(T v) {
  p('carrier/carrier.dart:3:3 sameg');
  return v;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:17:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  return r;
}
