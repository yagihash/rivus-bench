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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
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

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:40:5 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:65:5 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__pkg();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}
