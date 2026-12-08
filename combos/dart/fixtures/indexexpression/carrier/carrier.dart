import 'package:rivus_bench_rt/rt.dart';

class Ixflow_store_load__pkg {
  int _v = 0;
  int operator [](int i) {
    p('carrier/carrier.dart:5:16 Ixflow_store_load__pkg.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('carrier/carrier.dart:9:17 Ixflow_store_load__pkg.[]=');
    _v = x;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__pkg();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__pkg {
  int _v = 0;
  int operator [](int i) {
    p('carrier/carrier.dart:27:16 Ixctrl_1__pkg.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('carrier/carrier.dart:31:17 Ixctrl_1__pkg.[]=');
    _v = x;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__pkg();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load_string__pkg {
  String _v = "";
  String operator [](int i) {
    p('carrier/carrier.dart:49:19 Ixflow_store_load_string__pkg.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('carrier/carrier.dart:53:17 Ixflow_store_load_string__pkg.[]=');
    _v = x;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__pkg();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_2__pkg {
  String _v = "";
  String operator [](int i) {
    p('carrier/carrier.dart:71:19 Ixctrl_2__pkg.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('carrier/carrier.dart:75:17 Ixctrl_2__pkg.[]=');
    _v = x;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:81:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__pkg();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}
