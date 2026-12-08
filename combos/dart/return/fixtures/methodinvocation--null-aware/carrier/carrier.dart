import 'package:rivus_bench_rt/rt.dart';

class Fxflow_null_aware_arg__pkg {
  int m(int a) {
    p('carrier/carrier.dart:4:7 Fxflow_null_aware_arg__pkg.m');
    return a;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__pkg();
  final Fxflow_null_aware_arg__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxflow_null_aware_cond__pkg {
  int m(int a) {
    p('carrier/carrier.dart:22:7 Fxflow_null_aware_cond__pkg.m');
    return a;
  }
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:28:5 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__pkg();
  final Fxflow_null_aware_cond__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxctrl_1__pkg {
  int m(int a) {
    p('carrier/carrier.dart:40:7 Fxctrl_1__pkg.m');
    return a;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:46:5 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__pkg();
  final Fxctrl_1__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}
