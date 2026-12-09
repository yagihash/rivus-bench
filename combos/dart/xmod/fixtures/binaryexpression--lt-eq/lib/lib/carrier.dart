import 'package:rivus_bench_rt/rt.dart';

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodI');
  final u = 30;
  final r = ctxSrc <= 20;
  sink(r ? 1 : 0);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodC');
  final u = ctxSrc;
  final r = 10 <= 20;
  sink(r ? 1 : 0);
}
