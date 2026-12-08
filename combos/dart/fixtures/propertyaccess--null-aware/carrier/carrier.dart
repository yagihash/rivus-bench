import 'package:rivus_bench_rt/rt.dart';

class Gxflow_null_aware_field__pkg {
  final int _v;
  Gxflow_null_aware_field__pkg(this._v);
  int get v {
    p('carrier/carrier.dart:6:11 Gxflow_null_aware_field__pkg.v');
    return _v;
  }
  int get w {
    p('carrier/carrier.dart:10:11 Gxflow_null_aware_field__pkg.w');
    return _v + _v;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__pkg(a);
  final Gxflow_null_aware_field__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__pkg {
  final int _v;
  Gxflow_null_aware_cond__pkg(this._v);
  int get v {
    p('carrier/carrier.dart:30:11 Gxflow_null_aware_cond__pkg.v');
    return _v;
  }
  int get w {
    p('carrier/carrier.dart:34:11 Gxflow_null_aware_cond__pkg.w');
    return _v + _v;
  }
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__pkg(a);
  final Gxflow_null_aware_cond__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__pkg {
  final int _v;
  Gxctrl_1__pkg(this._v);
  int get v {
    p('carrier/carrier.dart:54:11 Gxctrl_1__pkg.v');
    return _v;
  }
  int get w {
    p('carrier/carrier.dart:58:11 Gxctrl_1__pkg.w');
    return _v + _v;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:64:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__pkg(a);
  final Gxctrl_1__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field_string__pkg {
  final String _v;
  Gxflow_null_aware_field_string__pkg(this._v);
  String get v {
    p('carrier/carrier.dart:78:14 Gxflow_null_aware_field_string__pkg.v');
    return _v;
  }
  String get w {
    p('carrier/carrier.dart:82:14 Gxflow_null_aware_field_string__pkg.w');
    return _v + _v;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:88:6 ctxPkgSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__pkg(a);
  final Gxflow_null_aware_field_string__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_2__pkg {
  final String _v;
  Gxctrl_2__pkg(this._v);
  String get v {
    p('carrier/carrier.dart:102:14 Gxctrl_2__pkg.v');
    return _v;
  }
  String get w {
    p('carrier/carrier.dart:106:14 Gxctrl_2__pkg.w');
    return _v + _v;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:112:6 ctxPkgSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__pkg(a);
  final Gxctrl_2__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}
