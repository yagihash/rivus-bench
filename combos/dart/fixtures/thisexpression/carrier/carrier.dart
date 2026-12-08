import 'package:rivus_bench_rt/rt.dart';

class Cellflow_this_field_chain__pkg {
  int v = 0;
  Cellflow_this_field_chain__pkg put(int x) {
    p('carrier/carrier.dart:5:34 Cellflow_this_field_chain__pkg.put');
    this.v = x;
    return this;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_1__pkg {
  int v = 0;
  Cellctrl_1__pkg put(int x) {
    p('carrier/carrier.dart:24:19 Cellctrl_1__pkg.put');
    this.v = x;
    return this;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain_string__pkg {
  String v = "";
  Cellflow_this_field_chain_string__pkg put(String x) {
    p('carrier/carrier.dart:43:41 Cellflow_this_field_chain_string__pkg.put');
    this.v = x;
    return this;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_2__pkg {
  String v = "";
  Cellctrl_2__pkg put(String x) {
    p('carrier/carrier.dart:62:19 Cellctrl_2__pkg.put');
    this.v = x;
    return this;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:69:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__pkg();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}
