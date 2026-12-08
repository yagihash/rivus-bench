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

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__pkg(a).a;
  sink(r);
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__pkg(a).a;
  sink(r);
}

class Spflow_superformal_arg_field_string__pkg {
  final String a;

  Spflow_superformal_arg_field_string__pkg(this.a) {
    p('carrier/carrier.dart:46:3 Spflow_superformal_arg_field_string__pkg');
  }
}

class Sqflow_superformal_arg_field_string__pkg extends Spflow_superformal_arg_field_string__pkg {
  Sqflow_superformal_arg_field_string__pkg(super.a);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:55:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__pkg(a).a;
  sinkString(r);
}

class Spctrl_2__pkg {
  final String a;

  Spctrl_2__pkg(this.a) {
    p('carrier/carrier.dart:66:3 Spctrl_2__pkg');
  }
}

class Sqctrl_2__pkg extends Spctrl_2__pkg {
  Sqctrl_2__pkg(super.a);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:75:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__pkg(a).a;
  sinkString(r);
}
