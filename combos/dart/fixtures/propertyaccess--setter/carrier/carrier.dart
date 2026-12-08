import 'package:rivus_bench_rt/rt.dart';

class Bxflow_set_get__pkg {
  int _v = 0;
  int get v {
    p('carrier/carrier.dart:5:11 Bxflow_set_get__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:9:7 Bxflow_set_get__pkg.v');
    _v = x;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__pkg();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__pkg {
  int _v = 0;
  int get v {
    p('carrier/carrier.dart:27:11 Bxctrl_1__pkg.v');
    return _v;
  }
  set v(int x) {
    p('carrier/carrier.dart:31:7 Bxctrl_1__pkg.v');
    _v = x;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__pkg();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get_string__pkg {
  String _v = "";
  String get v {
    p('carrier/carrier.dart:49:14 Bxflow_set_get_string__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:53:7 Bxflow_set_get_string__pkg.v');
    _v = x;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__pkg();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_2__pkg {
  String _v = "";
  String get v {
    p('carrier/carrier.dart:71:14 Bxctrl_2__pkg.v');
    return _v;
  }
  set v(String x) {
    p('carrier/carrier.dart:75:7 Bxctrl_2__pkg.v');
    _v = x;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:81:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__pkg();
  b.v = a;
  final r = b.v;
  sinkString(r);
}
