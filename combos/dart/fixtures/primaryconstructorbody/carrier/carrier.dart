import 'package:rivus_bench_rt/rt.dart';

class Qbflow_body_init_field__pkg(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:6:3 Qbflow_body_init_field__pkg');
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__pkg(a).y;
  sink(r);
}

class Qbctrl_1__pkg(final int x) {
  final int y;

  this : y = x {
    p('carrier/carrier.dart:22:3 Qbctrl_1__pkg');
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__pkg(a).y;
  sink(r);
}
