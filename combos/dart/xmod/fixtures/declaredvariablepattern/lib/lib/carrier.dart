import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final Object o = ctxSrc;
  final u = 20;
  if (o case int n) {
    sink(n);
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final Object o = 10;
  final u = ctxSrc;
  if (o case int n) {
    sink(n);
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSE');
  final Object o = ctxSrc;
  final u = "c20";
  if (o case String n) {
    sinkString(n);
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  final Object o = "c10";
  final u = ctxSrc;
  if (o case String n) {
    sinkString(n);
  }
}
