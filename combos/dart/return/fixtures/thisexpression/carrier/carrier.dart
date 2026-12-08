import 'package:rivus_bench_rt/rt.dart';

class Cellflow_this_field_chain__pkg {
  int v = 0;
  Cellflow_this_field_chain__pkg put(int x) {
    p('carrier/carrier.dart:5:34 Cellflow_this_field_chain__pkg.put');
    this.v = x;
    return this;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

class Cellctrl_1__pkg {
  int v = 0;
  Cellctrl_1__pkg put(int x) {
    p('carrier/carrier.dart:24:19 Cellctrl_1__pkg.put');
    this.v = x;
    return this;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}
