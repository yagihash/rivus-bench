import 'package:rivus_bench_rt/rt.dart';

class Rnflow_named_primary_field__pkg.make(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:6:3 Rnflow_named_primary_field__pkg.make');
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__pkg.make(a).x;
  sink(r);
}

class Rnctrl_1__pkg.make(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:22:3 Rnctrl_1__pkg.make');
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__pkg.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field_string__pkg.make(final String x) {
  final String y;

  this : y = x {
    p('carrier/carrier.dart:38:3 Rnflow_named_primary_field_string__pkg.make');
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__pkg.make(a).x;
  sinkString(r);
}

class Rnctrl_2__pkg.make(final String x) {
  final String y;

  this : y = x {
    p('carrier/carrier.dart:54:3 Rnctrl_2__pkg.make');
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__pkg.make(a).x;
  sinkString(r);
}
