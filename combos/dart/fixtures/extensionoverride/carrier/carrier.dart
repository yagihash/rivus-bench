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
