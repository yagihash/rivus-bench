import 'package:rivus_bench_rt/rt.dart';

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}
