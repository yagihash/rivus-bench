import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => ctxSrc,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    < 0 => 10,
    >= 5 => 20,
    _ => 30,
  };
  sink(x);
}
