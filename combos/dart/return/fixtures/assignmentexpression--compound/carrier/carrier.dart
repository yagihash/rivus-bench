import 'package:rivus_bench_rt/rt.dart';

class Cpflow_operator_arg__pkg {
  int v = 0;
  Cpflow_operator_arg__pkg operator +(int by) {
    p('carrier/carrier.dart:5:37 Cpflow_operator_arg__pkg.+');
    return Cpflow_operator_arg__pkg()..v = v + by;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__pkg();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}

class Cpctrl_1__pkg {
  int v = 0;
  Cpctrl_1__pkg operator +(int by) {
    p('carrier/carrier.dart:24:26 Cpctrl_1__pkg.+');
    return Cpctrl_1__pkg()..v = v + by;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:30:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__pkg();
  b.v = 20;
  b += a;
  final r = b.v;
  return r;
}
