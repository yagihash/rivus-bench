import 'package:rivus_bench_rt/rt.dart';

class Fxflow_setter_arg__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__pkg? next;
  int get v {
    p('carrier/carrier.dart:8:11 Fxflow_setter_arg__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:12:7 Fxflow_setter_arg__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:16:8 Fxflow_setter_arg__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:20:7 Fxflow_setter_arg__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:24:7 Fxflow_setter_arg__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:28:7 Fxflow_setter_arg__pkg.call');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__pkg();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxctrl_1__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__pkg? next;
  int get v {
    p('carrier/carrier.dart:51:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:55:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:59:8 Fxctrl_1__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:63:7 Fxctrl_1__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:67:7 Fxctrl_1__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:71:7 Fxctrl_1__pkg.call');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:77:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__pkg();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

class Fxflow_setter_arg_string__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__pkg? next;
  String get v {
    p('carrier/carrier.dart:94:14 Fxflow_setter_arg_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:98:7 Fxflow_setter_arg_string__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:102:8 Fxflow_setter_arg_string__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:106:10 Fxflow_setter_arg_string__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:110:10 Fxflow_setter_arg_string__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:114:10 Fxflow_setter_arg_string__pkg.call');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:120:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__pkg();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

class Fxctrl_2__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__pkg? next;
  String get v {
    p('carrier/carrier.dart:137:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:141:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:145:8 Fxctrl_2__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:149:10 Fxctrl_2__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:153:10 Fxctrl_2__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:157:10 Fxctrl_2__pkg.call');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:163:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__pkg();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}
