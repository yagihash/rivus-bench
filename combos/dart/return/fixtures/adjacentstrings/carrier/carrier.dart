import 'package:rivus_bench_rt/rt.dart';

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  return r;
}
