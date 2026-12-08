import 'package:rivus_bench_rt/rt.dart';

class Fxflow_section_field__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__pkg? next;
  int get v {
    p('carrier/carrier.dart:8:11 Fxflow_section_field__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:12:7 Fxflow_section_field__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:16:8 Fxflow_section_field__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:20:7 Fxflow_section_field__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:24:7 Fxflow_section_field__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:28:7 Fxflow_section_field__pkg.call');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__pkg()
    ..f = a
    ..v = b;
  final Fxflow_section_field__pkg? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_null_aware_cond__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__pkg? next;
  int get v {
    p('carrier/carrier.dart:55:11 Fxflow_null_aware_cond__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:59:7 Fxflow_null_aware_cond__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:63:8 Fxflow_null_aware_cond__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:67:7 Fxflow_null_aware_cond__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:71:7 Fxflow_null_aware_cond__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:75:7 Fxflow_null_aware_cond__pkg.call');
    return a;
  }
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:81:6 ctxPkgI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__pkg()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__pkg? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxctrl_1__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__pkg? next;
  int get v {
    p('carrier/carrier.dart:102:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:106:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:110:8 Fxctrl_1__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:114:7 Fxctrl_1__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:118:7 Fxctrl_1__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:122:7 Fxctrl_1__pkg.call');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:128:6 ctxPkgC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__pkg()
    ..f = a
    ..v = b;
  final Fxctrl_1__pkg? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sink(r);
}

class Fxflow_section_field_string__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__pkg? next;
  String get v {
    p('carrier/carrier.dart:149:14 Fxflow_section_field_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:153:7 Fxflow_section_field_string__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:157:8 Fxflow_section_field_string__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:161:10 Fxflow_section_field_string__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:165:10 Fxflow_section_field_string__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:169:10 Fxflow_section_field_string__pkg.call');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:175:6 ctxPkgSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__pkg()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__pkg? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

class Fxctrl_2__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__pkg? next;
  String get v {
    p('carrier/carrier.dart:196:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:200:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:204:8 Fxctrl_2__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:208:10 Fxctrl_2__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:212:10 Fxctrl_2__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:216:10 Fxctrl_2__pkg.call');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:222:6 ctxPkgSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__pkg()
    ..f = a
    ..v = b;
  final Fxctrl_2__pkg? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}
