import 'package:rivus_bench_rt/rt.dart';

class Shapeflow_factory_arg_field__xmod {
  final int n;
  Shapeflow_factory_arg_field__xmod._(this.n);

  factory Shapeflow_factory_arg_field__xmod(int n) {
    p('lib/lib/carrier.dart:7:11 Shapeflow_factory_arg_field__xmod');
    return Shapeflow_factory_arg_field__xmod._(n);
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__xmod(a).n;
  sink(r);
}

class Shapectrl_1__xmod {
  final int n;
  Shapectrl_1__xmod._(this.n);

  factory Shapectrl_1__xmod(int n) {
    p('lib/lib/carrier.dart:25:11 Shapectrl_1__xmod');
    return Shapectrl_1__xmod._(n);
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__xmod(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field_string__xmod {
  final String n;
  Shapeflow_factory_arg_field_string__xmod._(this.n);

  factory Shapeflow_factory_arg_field_string__xmod(String n) {
    p('lib/lib/carrier.dart:43:11 Shapeflow_factory_arg_field_string__xmod');
    return Shapeflow_factory_arg_field_string__xmod._(n);
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:49:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__xmod(a).n;
  sinkString(r);
}

class Shapectrl_2__xmod {
  final String n;
  Shapectrl_2__xmod._(this.n);

  factory Shapectrl_2__xmod(String n) {
    p('lib/lib/carrier.dart:61:11 Shapectrl_2__xmod');
    return Shapectrl_2__xmod._(n);
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:67:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__xmod(a).n;
  sinkString(r);
}
