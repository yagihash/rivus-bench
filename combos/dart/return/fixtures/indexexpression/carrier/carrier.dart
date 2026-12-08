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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__pkg();
  b[0] = a;
  final r = b[1];
  return r;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__pkg();
  b[0] = a;
  final r = b[1];
  return r;
}
