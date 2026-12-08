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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:26:6 ctxPkgSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}
