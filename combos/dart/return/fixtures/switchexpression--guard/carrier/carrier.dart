import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:5 ctxPkgC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  return x;
}
