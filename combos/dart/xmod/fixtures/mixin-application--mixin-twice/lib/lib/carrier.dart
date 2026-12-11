import 'package:rivus_bench_rt/rt.dart';

mixin Fiflow_mixin_twice__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:4:7 Fiflow_mixin_twice__xmod.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__xmod on Fiflow_mixin_twice__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:11:7 Seflow_mixin_twice__xmod.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__xmod with Fiflow_mixin_twice__xmod, Seflow_mixin_twice__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:29:7 Fictrl_1__xmod.pass');
    return v;
  }
}

mixin Sectrl_1__xmod on Fictrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:36:7 Sectrl_1__xmod.pass');
    return super.pass(v);
  }
}

class Htctrl_1__xmod with Fictrl_1__xmod, Sectrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:44:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:54:10 Fiflow_mixin_twice_string__xmod.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__xmod on Fiflow_mixin_twice_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:61:10 Seflow_mixin_twice_string__xmod.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__xmod with Fiflow_mixin_twice_string__xmod, Seflow_mixin_twice_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:69:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Htflow_mixin_twice_string__xmod();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fictrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:79:10 Fictrl_2__xmod.pass');
    return v;
  }
}

mixin Sectrl_2__xmod on Fictrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:86:10 Sectrl_2__xmod.pass');
    return super.pass(v);
  }
}

class Htctrl_2__xmod with Fictrl_2__xmod, Sectrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:94:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Htctrl_2__xmod();
  final r = h.pass(a);
  sinkString(r);
}
