import 'package:rivus_bench_rt/rt.dart';

class Fxflow_prefixed_field__xmod {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('lib/lib/carrier.dart:7:11 Fxflow_prefixed_field__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:11:7 Fxflow_prefixed_field__xmod.v');
    _v = x;
  }
  static int get s {
    p('lib/lib/carrier.dart:15:18 Fxflow_prefixed_field__xmod.s');
    return _s;
  }
  static set s(int x) {
    p('lib/lib/carrier.dart:19:14 Fxflow_prefixed_field__xmod.s');
    _s = x;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__xmod();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__xmod.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__xmod.s;
  sink(x + y + z);
}

class Fxctrl_1__xmod {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('lib/lib/carrier.dart:45:11 Fxctrl_1__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:49:7 Fxctrl_1__xmod.v');
    _v = x;
  }
  static int get s {
    p('lib/lib/carrier.dart:53:18 Fxctrl_1__xmod.s');
    return _s;
  }
  static set s(int x) {
    p('lib/lib/carrier.dart:57:14 Fxctrl_1__xmod.s');
    _s = x;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__xmod();
  o.f = a;
  o.v = b;
  Fxctrl_1__xmod.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__xmod.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field_string__xmod {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('lib/lib/carrier.dart:83:14 Fxflow_prefixed_field_string__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:87:7 Fxflow_prefixed_field_string__xmod.v');
    _v = x;
  }
  static String get s {
    p('lib/lib/carrier.dart:91:21 Fxflow_prefixed_field_string__xmod.s');
    return _s;
  }
  static set s(String x) {
    p('lib/lib/carrier.dart:95:14 Fxflow_prefixed_field_string__xmod.s');
    _s = x;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:101:6 ctxXmodSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__xmod();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__xmod.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__xmod.s;
  sinkString(x + y + z);
}

class Fxctrl_2__xmod {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('lib/lib/carrier.dart:121:14 Fxctrl_2__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:125:7 Fxctrl_2__xmod.v');
    _v = x;
  }
  static String get s {
    p('lib/lib/carrier.dart:129:21 Fxctrl_2__xmod.s');
    return _s;
  }
  static set s(String x) {
    p('lib/lib/carrier.dart:133:14 Fxctrl_2__xmod.s');
    _s = x;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:139:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__xmod();
  o.f = a;
  o.v = b;
  Fxctrl_2__xmod.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__xmod.s;
  sinkString(x + y + z);
}
