import 'package:rivus_bench_rt/rt.dart';

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  sink((r ? 1 : 0) + (s ? 2 : 0));
}
