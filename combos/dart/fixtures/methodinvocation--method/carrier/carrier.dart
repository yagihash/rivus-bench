import 'package:rivus_bench_rt/rt.dart';

class Fxflow_method_arg__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__pkg? next;
  int get v {
    p('carrier/carrier.dart:8:11 Fxflow_method_arg__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:12:7 Fxflow_method_arg__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:16:8 Fxflow_method_arg__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:20:7 Fxflow_method_arg__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:24:7 Fxflow_method_arg__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:28:7 Fxflow_method_arg__pkg.call');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__pkg();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxctrl_1__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__pkg? next;
  int get v {
    p('carrier/carrier.dart:50:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:54:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:58:8 Fxctrl_1__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:62:7 Fxctrl_1__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:66:7 Fxctrl_1__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:70:7 Fxctrl_1__pkg.call');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:76:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__pkg();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

class Fxflow_method_arg_string__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__pkg? next;
  String get v {
    p('carrier/carrier.dart:92:14 Fxflow_method_arg_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:96:7 Fxflow_method_arg_string__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:100:8 Fxflow_method_arg_string__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:104:10 Fxflow_method_arg_string__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:108:10 Fxflow_method_arg_string__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:112:10 Fxflow_method_arg_string__pkg.call');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:118:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__pkg();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

class Fxctrl_2__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__pkg? next;
  String get v {
    p('carrier/carrier.dart:134:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:138:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:142:8 Fxctrl_2__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:146:10 Fxctrl_2__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:150:10 Fxctrl_2__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:154:10 Fxctrl_2__pkg.call');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:160:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__pkg();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}
