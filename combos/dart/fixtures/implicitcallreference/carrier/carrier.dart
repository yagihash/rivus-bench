import 'package:rivus_bench_rt/rt.dart';

class Fxflow_call_through_ref__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__pkg? next;
  int get v {
    p('carrier/carrier.dart:8:11 Fxflow_call_through_ref__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:12:7 Fxflow_call_through_ref__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:16:8 Fxflow_call_through_ref__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:20:7 Fxflow_call_through_ref__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:24:7 Fxflow_call_through_ref__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:28:7 Fxflow_call_through_ref__pkg.call');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__pkg();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__pkg? next;
  int get v {
    p('carrier/carrier.dart:49:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:53:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:57:8 Fxctrl_1__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:61:7 Fxctrl_1__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:65:7 Fxctrl_1__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:69:7 Fxctrl_1__pkg.call');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:75:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__pkg();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref_string__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__pkg? next;
  String get v {
    p('carrier/carrier.dart:90:14 Fxflow_call_through_ref_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:94:7 Fxflow_call_through_ref_string__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:98:8 Fxflow_call_through_ref_string__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:102:10 Fxflow_call_through_ref_string__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:106:10 Fxflow_call_through_ref_string__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:110:10 Fxflow_call_through_ref_string__pkg.call');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:116:6 ctxPkgSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__pkg();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_2__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__pkg? next;
  String get v {
    p('carrier/carrier.dart:131:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:135:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:139:8 Fxctrl_2__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:143:10 Fxctrl_2__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:147:10 Fxctrl_2__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:151:10 Fxctrl_2__pkg.call');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:157:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__pkg();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}
