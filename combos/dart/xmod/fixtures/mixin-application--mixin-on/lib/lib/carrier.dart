import 'package:rivus_bench_rt/rt.dart';

class Boflow_mixin_on__xmod {
  int core(int v) {
    p('lib/lib/carrier.dart:4:7 Boflow_mixin_on__xmod.core');
    return v;
  }
}

mixin Rcflow_mixin_on__xmod on Boflow_mixin_on__xmod {
  int reach(int v) {
    p('lib/lib/carrier.dart:11:7 Rcflow_mixin_on__xmod.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__xmod extends Boflow_mixin_on__xmod with Rcflow_mixin_on__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__xmod();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_1__xmod {
  int core(int v) {
    p('lib/lib/carrier.dart:29:7 Boctrl_1__xmod.core');
    return v;
  }
}

mixin Rcctrl_1__xmod on Boctrl_1__xmod {
  int reach(int v) {
    p('lib/lib/carrier.dart:36:7 Rcctrl_1__xmod.reach');
    return core(v);
  }
}

class Hoctrl_1__xmod extends Boctrl_1__xmod with Rcctrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:44:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__xmod();
  final r = h.reach(a);
  sink(r);
}

class Boflow_mixin_on_string__xmod {
  String core(String v) {
    p('lib/lib/carrier.dart:54:10 Boflow_mixin_on_string__xmod.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__xmod on Boflow_mixin_on_string__xmod {
  String reach(String v) {
    p('lib/lib/carrier.dart:61:10 Rcflow_mixin_on_string__xmod.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__xmod extends Boflow_mixin_on_string__xmod with Rcflow_mixin_on_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:69:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__xmod();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_2__xmod {
  String core(String v) {
    p('lib/lib/carrier.dart:79:10 Boctrl_2__xmod.core');
    return v;
  }
}

mixin Rcctrl_2__xmod on Boctrl_2__xmod {
  String reach(String v) {
    p('lib/lib/carrier.dart:86:10 Rcctrl_2__xmod.reach');
    return core(v);
  }
}

class Hoctrl_2__xmod extends Boctrl_2__xmod with Rcctrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:94:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__xmod();
  final r = h.reach(a);
  sinkString(r);
}
