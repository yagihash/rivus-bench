import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}
