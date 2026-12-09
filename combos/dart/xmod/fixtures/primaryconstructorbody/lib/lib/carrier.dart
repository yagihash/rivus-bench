import 'package:rivus_bench_rt/rt.dart';

class Qbflow_body_init_field__xmod(final int x) {
  final int y;

  this : y = x {
    p('lib/lib/carrier.dart:6:3 Qbflow_body_init_field__xmod');
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__xmod(a).y;
  sink(r);
}

class Qbctrl_1__xmod(final int x) {
  final int y;

  this : y = x {
    p('lib/lib/carrier.dart:22:3 Qbctrl_1__xmod');
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__xmod(a).y;
  sink(r);
}

class Qbflow_body_init_field_string__xmod(final String x) {
  final String y;

  this : y = x {
    p('lib/lib/carrier.dart:38:3 Qbflow_body_init_field_string__xmod');
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__xmod(a).y;
  sinkString(r);
}

class Qbctrl_2__xmod(final String x) {
  final String y;

  this : y = x {
    p('lib/lib/carrier.dart:54:3 Qbctrl_2__xmod');
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__xmod(a).y;
  sinkString(r);
}
