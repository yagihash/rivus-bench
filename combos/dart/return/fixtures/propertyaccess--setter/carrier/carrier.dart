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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__pkg();
  b.v = a;
  final r = b.v;
  return r;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__pkg();
  b.v = a;
  final r = b.v;
  return r;
}
