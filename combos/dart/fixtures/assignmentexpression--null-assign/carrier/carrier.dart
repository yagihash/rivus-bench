import 'package:rivus_bench_rt/rt.dart';

class Fnflow_kept__pkg {
  int? _n;
  int? get n {
    p('carrier/carrier.dart:5:12 Fnflow_kept__pkg.n');
    return _n;
  }
  set n(int? x) {
    p('carrier/carrier.dart:9:7 Fnflow_kept__pkg.n');
    _n = x;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__pkg {
  int? _n;
  int? get n {
    p('carrier/carrier.dart:30:12 Fnflow_cond__pkg.n');
    return _n;
  }
  set n(int? x) {
    p('carrier/carrier.dart:34:7 Fnflow_cond__pkg.n');
    _n = x;
  }
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__pkg {
  int? _n;
  int? get n {
    p('carrier/carrier.dart:55:12 Fnctrl_1__pkg.n');
    return _n;
  }
  set n(int? x) {
    p('carrier/carrier.dart:59:7 Fnctrl_1__pkg.n');
    _n = x;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:65:6 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept_string__pkg {
  String? _n;
  String? get n {
    p('carrier/carrier.dart:80:15 Fnflow_kept_string__pkg.n');
    return _n;
  }
  set n(String? x) {
    p('carrier/carrier.dart:84:7 Fnflow_kept_string__pkg.n');
    _n = x;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:90:6 ctxPkgSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_2__pkg {
  String? _n;
  String? get n {
    p('carrier/carrier.dart:105:15 Fnctrl_2__pkg.n');
    return _n;
  }
  set n(String? x) {
    p('carrier/carrier.dart:109:7 Fnctrl_2__pkg.n');
    _n = x;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:115:6 ctxPkgSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}
