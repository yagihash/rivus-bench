import 'package:rivus_bench_rt/rt.dart';

class Fxflow_call_through_ref__xmod {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__xmod? next;
  int get v {
    p('lib/lib/carrier.dart:8:11 Fxflow_call_through_ref__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:12:7 Fxflow_call_through_ref__xmod.v');
    _v = x;
  }
  void put(int a) {
    p('lib/lib/carrier.dart:16:8 Fxflow_call_through_ref__xmod.put');
    h = a;
  }
  int m(int a) {
    p('lib/lib/carrier.dart:20:7 Fxflow_call_through_ref__xmod.m');
    return a;
  }
  int addf(int a) {
    p('lib/lib/carrier.dart:24:7 Fxflow_call_through_ref__xmod.addf');
    return f + a;
  }
  int call(int a) {
    p('lib/lib/carrier.dart:28:7 Fxflow_call_through_ref__xmod.call');
    return a;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__xmod();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__xmod {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__xmod? next;
  int get v {
    p('lib/lib/carrier.dart:49:11 Fxctrl_1__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:53:7 Fxctrl_1__xmod.v');
    _v = x;
  }
  void put(int a) {
    p('lib/lib/carrier.dart:57:8 Fxctrl_1__xmod.put');
    h = a;
  }
  int m(int a) {
    p('lib/lib/carrier.dart:61:7 Fxctrl_1__xmod.m');
    return a;
  }
  int addf(int a) {
    p('lib/lib/carrier.dart:65:7 Fxctrl_1__xmod.addf');
    return f + a;
  }
  int call(int a) {
    p('lib/lib/carrier.dart:69:7 Fxctrl_1__xmod.call');
    return a;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:75:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__xmod();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref_string__xmod {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__xmod? next;
  String get v {
    p('lib/lib/carrier.dart:90:14 Fxflow_call_through_ref_string__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:94:7 Fxflow_call_through_ref_string__xmod.v');
    _v = x;
  }
  void put(String a) {
    p('lib/lib/carrier.dart:98:8 Fxflow_call_through_ref_string__xmod.put');
    h = a;
  }
  String m(String a) {
    p('lib/lib/carrier.dart:102:10 Fxflow_call_through_ref_string__xmod.m');
    return a;
  }
  String addf(String a) {
    p('lib/lib/carrier.dart:106:10 Fxflow_call_through_ref_string__xmod.addf');
    return f + a;
  }
  String call(String a) {
    p('lib/lib/carrier.dart:110:10 Fxflow_call_through_ref_string__xmod.call');
    return a;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:116:6 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__xmod();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_2__xmod {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__xmod? next;
  String get v {
    p('lib/lib/carrier.dart:131:14 Fxctrl_2__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:135:7 Fxctrl_2__xmod.v');
    _v = x;
  }
  void put(String a) {
    p('lib/lib/carrier.dart:139:8 Fxctrl_2__xmod.put');
    h = a;
  }
  String m(String a) {
    p('lib/lib/carrier.dart:143:10 Fxctrl_2__xmod.m');
    return a;
  }
  String addf(String a) {
    p('lib/lib/carrier.dart:147:10 Fxctrl_2__xmod.addf');
    return f + a;
  }
  String call(String a) {
    p('lib/lib/carrier.dart:151:10 Fxctrl_2__xmod.call');
    return a;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:157:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__xmod();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}
