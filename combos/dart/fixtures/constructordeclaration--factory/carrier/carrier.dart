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
