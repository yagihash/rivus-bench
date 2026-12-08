import 'package:rivus_bench_rt/rt.dart';

class Gtflow_getter_field_result__pkg {
  int s = 0;
  int get g {
    p('carrier/carrier.dart:5:11 Gtflow_getter_field_result__pkg.g');
    return s;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__pkg();
  o.s = a;
  final r = o.g;
  return r;
}

class Gtctrl_1__pkg {
  int s = 0;
  int get g {
    p('carrier/carrier.dart:23:11 Gtctrl_1__pkg.g');
    return s;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__pkg();
  o.s = a;
  final r = o.g;
  return r;
}
