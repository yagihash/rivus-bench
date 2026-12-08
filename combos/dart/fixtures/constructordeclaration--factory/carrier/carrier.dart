import 'package:rivus_bench_rt/rt.dart';

class Shapeflow_factory_arg_field__pkg {
  final int n;
  Shapeflow_factory_arg_field__pkg._(this.n);

  factory Shapeflow_factory_arg_field__pkg(int n) {
    p('carrier/carrier.dart:7:11 Shapeflow_factory_arg_field__pkg');
    return Shapeflow_factory_arg_field__pkg._(n);
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__pkg(a).n;
  sink(r);
}

class Shapectrl_1__pkg {
  final int n;
  Shapectrl_1__pkg._(this.n);

  factory Shapectrl_1__pkg(int n) {
    p('carrier/carrier.dart:25:11 Shapectrl_1__pkg');
    return Shapectrl_1__pkg._(n);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__pkg(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field_string__pkg {
  final String n;
  Shapeflow_factory_arg_field_string__pkg._(this.n);

  factory Shapeflow_factory_arg_field_string__pkg(String n) {
    p('carrier/carrier.dart:43:11 Shapeflow_factory_arg_field_string__pkg');
    return Shapeflow_factory_arg_field_string__pkg._(n);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:49:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__pkg(a).n;
  sinkString(r);
}

class Shapectrl_2__pkg {
  final String n;
  Shapectrl_2__pkg._(this.n);

  factory Shapectrl_2__pkg(String n) {
    p('carrier/carrier.dart:61:11 Shapectrl_2__pkg');
    return Shapectrl_2__pkg._(n);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:67:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__pkg(a).n;
  sinkString(r);
}
