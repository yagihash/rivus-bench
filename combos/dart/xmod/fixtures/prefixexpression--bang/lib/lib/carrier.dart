import 'package:rivus_bench_rt/rt.dart';

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}
