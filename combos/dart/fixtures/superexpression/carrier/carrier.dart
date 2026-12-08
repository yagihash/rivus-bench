import 'package:rivus_bench_rt/rt.dart';

class Upflow_super_method_arg__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:4:7 Upflow_super_method_arg__pkg.pass');
    return x;
  }
}
class Downflow_super_method_arg__pkg extends Upflow_super_method_arg__pkg {
  @override
  int pass(int x) {
    p('carrier/carrier.dart:11:7 Downflow_super_method_arg__pkg.pass');
    return super.pass(x);
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__pkg();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:27:7 Upctrl_1__pkg.pass');
    return x;
  }
}
class Downctrl_1__pkg extends Upctrl_1__pkg {
  @override
  int pass(int x) {
    p('carrier/carrier.dart:34:7 Downctrl_1__pkg.pass');
    return super.pass(x);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__pkg();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg_string__pkg {
  String pass(String x) {
    p('carrier/carrier.dart:50:10 Upflow_super_method_arg_string__pkg.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__pkg extends Upflow_super_method_arg_string__pkg {
  @override
  String pass(String x) {
    p('carrier/carrier.dart:57:10 Downflow_super_method_arg_string__pkg.pass');
    return super.pass(x);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__pkg();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_2__pkg {
  String pass(String x) {
    p('carrier/carrier.dart:73:10 Upctrl_2__pkg.pass');
    return x;
  }
}
class Downctrl_2__pkg extends Upctrl_2__pkg {
  @override
  String pass(String x) {
    p('carrier/carrier.dart:80:10 Downctrl_2__pkg.pass');
    return super.pass(x);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:86:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__pkg();
  final r = o.pass(a);
  sinkString(r);
}
