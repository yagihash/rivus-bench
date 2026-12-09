import 'package:rivus_bench_rt/rt.dart';

class Cellflow_this_field_chain__xmod {
  int v = 0;
  Cellflow_this_field_chain__xmod put(int x) {
    p('lib/lib/carrier.dart:5:35 Cellflow_this_field_chain__xmod.put');
    this.v = x;
    return this;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__xmod();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellctrl_1__xmod {
  int v = 0;
  Cellctrl_1__xmod put(int x) {
    p('lib/lib/carrier.dart:24:20 Cellctrl_1__xmod.put');
    this.v = x;
    return this;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__xmod();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

class Cellflow_this_field_chain_string__xmod {
  String v = "";
  Cellflow_this_field_chain_string__xmod put(String x) {
    p('lib/lib/carrier.dart:43:42 Cellflow_this_field_chain_string__xmod.put');
    this.v = x;
    return this;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__xmod();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

class Cellctrl_2__xmod {
  String v = "";
  Cellctrl_2__xmod put(String x) {
    p('lib/lib/carrier.dart:62:20 Cellctrl_2__xmod.put');
    this.v = x;
    return this;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:69:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__xmod();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}
