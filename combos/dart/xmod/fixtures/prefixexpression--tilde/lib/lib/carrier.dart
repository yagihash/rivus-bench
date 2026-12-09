import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 20;
  final x = ~ctxSrc;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodC');
  final u = ctxSrc;
  final x = ~10;
  sink(x);
}
