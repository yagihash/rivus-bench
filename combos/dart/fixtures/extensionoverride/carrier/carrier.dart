import 'package:rivus_bench_rt/rt.dart';

class Eoflow_extension_override_getter__pkg {
  int v = 0;
}

extension EoExtflow_extension_override_getter__pkg on Eoflow_extension_override_getter__pkg {
  int get peek {
    p('carrier/carrier.dart:8:11 EoExtflow_extension_override_getter__pkg.peek');
    return v;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__pkg();
  b.v = a;
  final r = EoExtflow_extension_override_getter__pkg(b).peek;
  sink(r);
}

class Eoctrl_1__pkg {
  int v = 0;
}

extension EoExtctrl_1__pkg on Eoctrl_1__pkg {
  int get peek {
    p('carrier/carrier.dart:29:11 EoExtctrl_1__pkg.peek');
    return v;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__pkg();
  b.v = a;
  final r = EoExtctrl_1__pkg(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter_string__pkg {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__pkg on Eoflow_extension_override_getter_string__pkg {
  String get peek {
    p('carrier/carrier.dart:50:14 EoExtflow_extension_override_getter_string__pkg.peek');
    return v;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:56:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__pkg();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__pkg(b).peek;
  sinkString(r);
}

class Eoctrl_2__pkg {
  String v = "";
}

extension EoExtctrl_2__pkg on Eoctrl_2__pkg {
  String get peek {
    p('carrier/carrier.dart:71:14 EoExtctrl_2__pkg.peek');
    return v;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:77:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__pkg();
  b.v = a;
  final r = EoExtctrl_2__pkg(b).peek;
  sinkString(r);
}
