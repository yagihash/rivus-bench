import 'package:rivus_bench_rt/rt.dart';

class Eoflow_extension_override_getter__xmod {
  int v = 0;
}

extension EoExtflow_extension_override_getter__xmod on Eoflow_extension_override_getter__xmod {
  int get peek {
    p('lib/lib/carrier.dart:8:11 EoExtflow_extension_override_getter__xmod.peek');
    return v;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__xmod();
  b.v = a;
  final r = EoExtflow_extension_override_getter__xmod(b).peek;
  sink(r);
}

class Eoctrl_1__xmod {
  int v = 0;
}

extension EoExtctrl_1__xmod on Eoctrl_1__xmod {
  int get peek {
    p('lib/lib/carrier.dart:29:11 EoExtctrl_1__xmod.peek');
    return v;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__xmod();
  b.v = a;
  final r = EoExtctrl_1__xmod(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter_string__xmod {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__xmod on Eoflow_extension_override_getter_string__xmod {
  String get peek {
    p('lib/lib/carrier.dart:50:14 EoExtflow_extension_override_getter_string__xmod.peek');
    return v;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:56:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__xmod();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__xmod(b).peek;
  sinkString(r);
}

class Eoctrl_2__xmod {
  String v = "";
}

extension EoExtctrl_2__xmod on Eoctrl_2__xmod {
  String get peek {
    p('lib/lib/carrier.dart:71:14 EoExtctrl_2__xmod.peek');
    return v;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:77:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__xmod();
  b.v = a;
  final r = EoExtctrl_2__xmod(b).peek;
  sinkString(r);
}
