import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgI');
  int x;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  int x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}
