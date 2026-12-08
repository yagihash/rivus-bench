import 'package:rivus_bench_rt/rt.dart';

class Fxflow_prefixed_field__pkg {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('carrier/carrier.dart:7:11 Fxflow_prefixed_field__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:11:7 Fxflow_prefixed_field__pkg.v');
    _v = x;
  }
  static int get s {
    p('carrier/carrier.dart:15:18 Fxflow_prefixed_field__pkg.s');
    return _s;
  }
  static set s(int x) {
    p('carrier/carrier.dart:19:14 Fxflow_prefixed_field__pkg.s');
    _s = x;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:25:6 ctxPkgE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__pkg();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__pkg.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__pkg.s;
  sink(x + y + z);
}

class Fxctrl_1__pkg {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('carrier/carrier.dart:45:11 Fxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:49:7 Fxctrl_1__pkg.v');
    _v = x;
  }
  static int get s {
    p('carrier/carrier.dart:53:18 Fxctrl_1__pkg.s');
    return _s;
  }
  static set s(int x) {
    p('carrier/carrier.dart:57:14 Fxctrl_1__pkg.s');
    _s = x;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__pkg();
  o.f = a;
  o.v = b;
  Fxctrl_1__pkg.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__pkg.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field_string__pkg {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('carrier/carrier.dart:83:14 Fxflow_prefixed_field_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:87:7 Fxflow_prefixed_field_string__pkg.v');
    _v = x;
  }
  static String get s {
    p('carrier/carrier.dart:91:21 Fxflow_prefixed_field_string__pkg.s');
    return _s;
  }
  static set s(String x) {
    p('carrier/carrier.dart:95:14 Fxflow_prefixed_field_string__pkg.s');
    _s = x;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:101:6 ctxPkgSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__pkg();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__pkg.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__pkg.s;
  sinkString(x + y + z);
}

class Fxctrl_2__pkg {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('carrier/carrier.dart:121:14 Fxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:125:7 Fxctrl_2__pkg.v');
    _v = x;
  }
  static String get s {
    p('carrier/carrier.dart:129:21 Fxctrl_2__pkg.s');
    return _s;
  }
  static set s(String x) {
    p('carrier/carrier.dart:133:14 Fxctrl_2__pkg.s');
    _s = x;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:139:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__pkg();
  o.f = a;
  o.v = b;
  Fxctrl_2__pkg.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__pkg.s;
  sinkString(x + y + z);
}
