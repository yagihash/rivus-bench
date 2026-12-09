import 'package:rivus_bench_rt/rt.dart';

T sameg<T>(T v) {
  p('lib/lib/carrier.dart:3:3 sameg');
  return v;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:26:6 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}
