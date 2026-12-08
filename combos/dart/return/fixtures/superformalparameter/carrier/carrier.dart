import 'package:rivus_bench_rt/rt.dart';

class Spflow_superformal_arg_field__pkg {
  final int a;

  Spflow_superformal_arg_field__pkg(this.a) {
    p('carrier/carrier.dart:6:3 Spflow_superformal_arg_field__pkg');
  }
}

class Sqflow_superformal_arg_field__pkg extends Spflow_superformal_arg_field__pkg {
  Sqflow_superformal_arg_field__pkg(super.a);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__pkg(a).a;
  return r;
}

class Spctrl_1__pkg {
  final int a;

  Spctrl_1__pkg(this.a) {
    p('carrier/carrier.dart:26:3 Spctrl_1__pkg');
  }
}

class Sqctrl_1__pkg extends Spctrl_1__pkg {
  Sqctrl_1__pkg(super.a);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:35:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__pkg(a).a;
  return r;
}
