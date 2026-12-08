import 'package:rivus_bench_rt/rt.dart';

class Fxflow_implicit_call_arg_result__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__pkg? next;
  int get v {
    p('carrier/carrier.dart:8:11 Fxflow_implicit_call_arg_result__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:12:7 Fxflow_implicit_call_arg_result__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:16:8 Fxflow_implicit_call_arg_result__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:20:7 Fxflow_implicit_call_arg_result__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:24:7 Fxflow_implicit_call_arg_result__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:28:7 Fxflow_implicit_call_arg_result__pkg.call');
    return a;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__pkg();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__pkg {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__pkg? next;
  int get v {
    p('carrier/carrier.dart:48:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:52:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  void put(int a) {
    p('carrier/carrier.dart:56:8 Fxctrl_1__pkg.put');
    h = a;
  }
  int m(int a) {
    p('carrier/carrier.dart:60:7 Fxctrl_1__pkg.m');
    return a;
  }
  int addf(int a) {
    p('carrier/carrier.dart:64:7 Fxctrl_1__pkg.addf');
    return f + a;
  }
  int call(int a) {
    p('carrier/carrier.dart:68:7 Fxctrl_1__pkg.call');
    return a;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:74:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__pkg();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result_string__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__pkg? next;
  String get v {
    p('carrier/carrier.dart:88:14 Fxflow_implicit_call_arg_result_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:92:7 Fxflow_implicit_call_arg_result_string__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:96:8 Fxflow_implicit_call_arg_result_string__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:100:10 Fxflow_implicit_call_arg_result_string__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:104:10 Fxflow_implicit_call_arg_result_string__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:108:10 Fxflow_implicit_call_arg_result_string__pkg.call');
    return a;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:114:6 ctxPkgSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__pkg();
  final r = o(a);
  sinkString(r);
}

class Fxctrl_2__pkg {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__pkg? next;
  String get v {
    p('carrier/carrier.dart:128:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:132:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  void put(String a) {
    p('carrier/carrier.dart:136:8 Fxctrl_2__pkg.put');
    h = a;
  }
  String m(String a) {
    p('carrier/carrier.dart:140:10 Fxctrl_2__pkg.m');
    return a;
  }
  String addf(String a) {
    p('carrier/carrier.dart:144:10 Fxctrl_2__pkg.addf');
    return f + a;
  }
  String call(String a) {
    p('carrier/carrier.dart:148:10 Fxctrl_2__pkg.call');
    return a;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:154:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__pkg();
  final r = o(a);
  sinkString(r);
}
