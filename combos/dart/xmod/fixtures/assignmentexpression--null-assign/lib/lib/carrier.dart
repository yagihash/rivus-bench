import 'package:rivus_bench_rt/rt.dart';

class Fnflow_kept__xmod {
  int? _n;
  int? get n {
    p('lib/lib/carrier.dart:5:12 Fnflow_kept__xmod.n');
    return _n;
  }
  set n(int? x) {
    p('lib/lib/carrier.dart:9:7 Fnflow_kept__xmod.n');
    _n = x;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__xmod();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__xmod {
  int? _n;
  int? get n {
    p('lib/lib/carrier.dart:30:12 Fnflow_cond__xmod.n');
    return _n;
  }
  set n(int? x) {
    p('lib/lib/carrier.dart:34:7 Fnflow_cond__xmod.n');
    _n = x;
  }
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__xmod();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__xmod {
  int? _n;
  int? get n {
    p('lib/lib/carrier.dart:55:12 Fnctrl_1__xmod.n');
    return _n;
  }
  set n(int? x) {
    p('lib/lib/carrier.dart:59:7 Fnctrl_1__xmod.n');
    _n = x;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:65:6 ctxXmodC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__xmod();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept_string__xmod {
  String? _n;
  String? get n {
    p('lib/lib/carrier.dart:80:15 Fnflow_kept_string__xmod.n');
    return _n;
  }
  set n(String? x) {
    p('lib/lib/carrier.dart:84:7 Fnflow_kept_string__xmod.n');
    _n = x;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:90:6 ctxXmodSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__xmod();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_2__xmod {
  String? _n;
  String? get n {
    p('lib/lib/carrier.dart:105:15 Fnctrl_2__xmod.n');
    return _n;
  }
  set n(String? x) {
    p('lib/lib/carrier.dart:109:7 Fnctrl_2__xmod.n');
    _n = x;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:115:6 ctxXmodSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__xmod();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}
