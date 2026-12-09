import 'package:rivus_bench_rt/rt.dart';

class Rnflow_named_primary_field__xmod.make(final int x) {
  final int y;

  this : y = x {
    p('lib/lib/carrier.dart:6:3 Rnflow_named_primary_field__xmod.make');
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__xmod.make(a).x;
  sink(r);
}

class Rnctrl_1__xmod.make(final int x) {
  final int y;

  this : y = x {
    p('lib/lib/carrier.dart:22:3 Rnctrl_1__xmod.make');
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__xmod.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field_string__xmod.make(final String x) {
  final String y;

  this : y = x {
    p('lib/lib/carrier.dart:38:3 Rnflow_named_primary_field_string__xmod.make');
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__xmod.make(a).x;
  sinkString(r);
}

class Rnctrl_2__xmod.make(final String x) {
  final String y;

  this : y = x {
    p('lib/lib/carrier.dart:54:3 Rnctrl_2__xmod.make');
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__xmod.make(a).x;
  sinkString(r);
}
