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
