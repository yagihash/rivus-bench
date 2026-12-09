import 'package:rivus_bench_rt/rt.dart';

class Fxflow_null_aware_arg__xmod {
  int m(int a) {
    p('lib/lib/carrier.dart:4:7 Fxflow_null_aware_arg__xmod.m');
    return a;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__xmod();
  final Fxflow_null_aware_arg__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__xmod {
  int m(int a) {
    p('lib/lib/carrier.dart:22:7 Fxflow_null_aware_cond__xmod.m');
    return a;
  }
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:28:6 ctxXmodI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__xmod();
  final Fxflow_null_aware_cond__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__xmod {
  int m(int a) {
    p('lib/lib/carrier.dart:40:7 Fxctrl_1__xmod.m');
    return a;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:46:6 ctxXmodC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__xmod();
  final Fxctrl_1__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg_string__xmod {
  String m(String a) {
    p('lib/lib/carrier.dart:58:10 Fxflow_null_aware_arg_string__xmod.m');
    return a;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:64:6 ctxXmodSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__xmod();
  final Fxflow_null_aware_arg_string__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_2__xmod {
  String m(String a) {
    p('lib/lib/carrier.dart:76:10 Fxctrl_2__xmod.m');
    return a;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:82:6 ctxXmodSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__xmod();
  final Fxctrl_2__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}
