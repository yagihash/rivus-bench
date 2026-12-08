import 'package:rivus_bench_rt/rt.dart';

class Kflow_const_arg_getter__pkg {
  final int a;
  final int b;
  const Kflow_const_arg_getter__pkg(this.a) : b = 0;

  int get sum {
    p('carrier/carrier.dart:8:11 Kflow_const_arg_getter__pkg.sum');
    return a + b;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__pkg(a).sum;
  sink(r);
}

class Kctrl_1__pkg {
  final int a;
  final int b;
  const Kctrl_1__pkg(this.a) : b = 0;

  int get sum {
    p('carrier/carrier.dart:27:11 Kctrl_1__pkg.sum');
    return a + b;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__pkg(a).sum;
  sink(r);
}

class Kflow_const_arg_getter_string__pkg {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__pkg(this.a) : b = "";

  String get sum {
    p('carrier/carrier.dart:46:14 Kflow_const_arg_getter_string__pkg.sum');
    return a + b;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:52:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__pkg(a).sum;
  sinkString(r);
}

class Kctrl_2__pkg {
  final String a;
  final String b;
  const Kctrl_2__pkg(this.a) : b = "";

  String get sum {
    p('carrier/carrier.dart:65:14 Kctrl_2__pkg.sum');
    return a + b;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:71:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__pkg(a).sum;
  sinkString(r);
}
