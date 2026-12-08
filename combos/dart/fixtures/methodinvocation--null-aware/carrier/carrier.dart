import 'package:rivus_bench_rt/rt.dart';

class Fxflow_null_aware_arg__pkg {
  int m(int a) {
    p('carrier/carrier.dart:4:7 Fxflow_null_aware_arg__pkg.m');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__pkg();
  final Fxflow_null_aware_arg__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__pkg {
  int m(int a) {
    p('carrier/carrier.dart:22:7 Fxflow_null_aware_cond__pkg.m');
    return a;
  }
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:28:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__pkg();
  final Fxflow_null_aware_cond__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__pkg {
  int m(int a) {
    p('carrier/carrier.dart:40:7 Fxctrl_1__pkg.m');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:46:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__pkg();
  final Fxctrl_1__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg_string__pkg {
  String m(String a) {
    p('carrier/carrier.dart:58:10 Fxflow_null_aware_arg_string__pkg.m');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:64:6 ctxPkgSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__pkg();
  final Fxflow_null_aware_arg_string__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_2__pkg {
  String m(String a) {
    p('carrier/carrier.dart:76:10 Fxctrl_2__pkg.m');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:82:6 ctxPkgSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__pkg();
  final Fxctrl_2__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}
