import 'package:rivus_bench_rt/rt.dart';

class Gxflow_null_aware_field__xmod {
  final int _v;
  Gxflow_null_aware_field__xmod(this._v);
  int get v {
    p('lib/lib/carrier.dart:6:11 Gxflow_null_aware_field__xmod.v');
    return _v;
  }
  int get w {
    p('lib/lib/carrier.dart:10:11 Gxflow_null_aware_field__xmod.w');
    return _v + _v;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__xmod(a);
  final Gxflow_null_aware_field__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__xmod {
  final int _v;
  Gxflow_null_aware_cond__xmod(this._v);
  int get v {
    p('lib/lib/carrier.dart:30:11 Gxflow_null_aware_cond__xmod.v');
    return _v;
  }
  int get w {
    p('lib/lib/carrier.dart:34:11 Gxflow_null_aware_cond__xmod.w');
    return _v + _v;
  }
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__xmod(a);
  final Gxflow_null_aware_cond__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__xmod {
  final int _v;
  Gxctrl_1__xmod(this._v);
  int get v {
    p('lib/lib/carrier.dart:54:11 Gxctrl_1__xmod.v');
    return _v;
  }
  int get w {
    p('lib/lib/carrier.dart:58:11 Gxctrl_1__xmod.w');
    return _v + _v;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:64:6 ctxXmodC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__xmod(a);
  final Gxctrl_1__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field_string__xmod {
  final String _v;
  Gxflow_null_aware_field_string__xmod(this._v);
  String get v {
    p('lib/lib/carrier.dart:78:14 Gxflow_null_aware_field_string__xmod.v');
    return _v;
  }
  String get w {
    p('lib/lib/carrier.dart:82:14 Gxflow_null_aware_field_string__xmod.w');
    return _v + _v;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:88:6 ctxXmodSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__xmod(a);
  final Gxflow_null_aware_field_string__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_2__xmod {
  final String _v;
  Gxctrl_2__xmod(this._v);
  String get v {
    p('lib/lib/carrier.dart:102:14 Gxctrl_2__xmod.v');
    return _v;
  }
  String get w {
    p('lib/lib/carrier.dart:106:14 Gxctrl_2__xmod.w');
    return _v + _v;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:112:6 ctxXmodSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__xmod(a);
  final Gxctrl_2__xmod? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}
