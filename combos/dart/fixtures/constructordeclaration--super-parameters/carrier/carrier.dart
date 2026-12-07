import 'package:rivus_bench_rt/rt.dart';

class Baseflow_super_arg_field__pkg {
  final int a;
  final int b;
  Baseflow_super_arg_field__pkg(this.a, this.b);
}

class Derivedflow_super_arg_field__pkg extends Baseflow_super_arg_field__pkg {
  Derivedflow_super_arg_field__pkg(super.a, super.b);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__pkg(a, 0).a;
  sink(r);
}

class Basectrl_1__pkg {
  final int a;
  final int b;
  Basectrl_1__pkg(this.a, this.b);
}

class Derivedctrl_1__pkg extends Basectrl_1__pkg {
  Derivedctrl_1__pkg(super.a, super.b);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__pkg(a, 0).a;
  sink(r);
}
