import 'package:rivus_bench_rt/rt.dart';

class Fxflow_implicit_call_arg_result__xmod {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__xmod? next;
  int get v {
    p('lib/lib/carrier.dart:8:11 Fxflow_implicit_call_arg_result__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:12:7 Fxflow_implicit_call_arg_result__xmod.v');
    _v = x;
  }
  void put(int a) {
    p('lib/lib/carrier.dart:16:8 Fxflow_implicit_call_arg_result__xmod.put');
    h = a;
  }
  int m(int a) {
    p('lib/lib/carrier.dart:20:7 Fxflow_implicit_call_arg_result__xmod.m');
    return a;
  }
  int addf(int a) {
    p('lib/lib/carrier.dart:24:7 Fxflow_implicit_call_arg_result__xmod.addf');
    return f + a;
  }
  int call(int a) {
    p('lib/lib/carrier.dart:28:7 Fxflow_implicit_call_arg_result__xmod.call');
    return a;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__xmod();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__xmod {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__xmod? next;
  int get v {
    p('lib/lib/carrier.dart:48:11 Fxctrl_1__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:52:7 Fxctrl_1__xmod.v');
    _v = x;
  }
  void put(int a) {
    p('lib/lib/carrier.dart:56:8 Fxctrl_1__xmod.put');
    h = a;
  }
  int m(int a) {
    p('lib/lib/carrier.dart:60:7 Fxctrl_1__xmod.m');
    return a;
  }
  int addf(int a) {
    p('lib/lib/carrier.dart:64:7 Fxctrl_1__xmod.addf');
    return f + a;
  }
  int call(int a) {
    p('lib/lib/carrier.dart:68:7 Fxctrl_1__xmod.call');
    return a;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:74:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__xmod();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result_string__xmod {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__xmod? next;
  String get v {
    p('lib/lib/carrier.dart:88:14 Fxflow_implicit_call_arg_result_string__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:92:7 Fxflow_implicit_call_arg_result_string__xmod.v');
    _v = x;
  }
  void put(String a) {
    p('lib/lib/carrier.dart:96:8 Fxflow_implicit_call_arg_result_string__xmod.put');
    h = a;
  }
  String m(String a) {
    p('lib/lib/carrier.dart:100:10 Fxflow_implicit_call_arg_result_string__xmod.m');
    return a;
  }
  String addf(String a) {
    p('lib/lib/carrier.dart:104:10 Fxflow_implicit_call_arg_result_string__xmod.addf');
    return f + a;
  }
  String call(String a) {
    p('lib/lib/carrier.dart:108:10 Fxflow_implicit_call_arg_result_string__xmod.call');
    return a;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:114:6 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__xmod();
  final r = o(a);
  sinkString(r);
}

class Fxctrl_2__xmod {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__xmod? next;
  String get v {
    p('lib/lib/carrier.dart:128:14 Fxctrl_2__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:132:7 Fxctrl_2__xmod.v');
    _v = x;
  }
  void put(String a) {
    p('lib/lib/carrier.dart:136:8 Fxctrl_2__xmod.put');
    h = a;
  }
  String m(String a) {
    p('lib/lib/carrier.dart:140:10 Fxctrl_2__xmod.m');
    return a;
  }
  String addf(String a) {
    p('lib/lib/carrier.dart:144:10 Fxctrl_2__xmod.addf');
    return f + a;
  }
  String call(String a) {
    p('lib/lib/carrier.dart:148:10 Fxctrl_2__xmod.call');
    return a;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:154:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__xmod();
  final r = o(a);
  sinkString(r);
}
