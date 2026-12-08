import 'package:rivus_bench_rt/rt.dart';

class Rnflow_named_primary_field__pkg.make(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:6:3 Rnflow_named_primary_field__pkg.make');
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__pkg.make(a).x;
  return r;
}

class Rnctrl_1__pkg.make(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:22:3 Rnctrl_1__pkg.make');
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__pkg.make(a).x;
  return r;
}
