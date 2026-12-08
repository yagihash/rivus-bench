import 'package:rivus_bench_rt/rt.dart';

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgI');
  final u = 30;
  final r = !(ctxSrc >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final u = ctxSrc;
  final r = !(10 >= 0);
  final s = !20.isEven;
  return (r ? 1 : 0) + (s ? 2 : 0);
}
