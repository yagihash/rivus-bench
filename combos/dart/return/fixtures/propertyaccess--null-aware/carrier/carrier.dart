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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__pkg(a);
  final Gxflow_null_aware_field__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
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

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:40:5 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__pkg(a);
  final Gxflow_null_aware_cond__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:64:5 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__pkg(a);
  final Gxctrl_1__pkg? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}
