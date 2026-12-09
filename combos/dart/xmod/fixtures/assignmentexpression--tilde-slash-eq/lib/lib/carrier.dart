import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  sink(y);
}
