import 'package:rivus_bench_rt/rt.dart';

class Spflow_superformal_arg_field__xmod {
  final int a;

  Spflow_superformal_arg_field__xmod(this.a) {
    p('lib/lib/carrier.dart:6:3 Spflow_superformal_arg_field__xmod');
  }
}

class Sqflow_superformal_arg_field__xmod extends Spflow_superformal_arg_field__xmod {
  Sqflow_superformal_arg_field__xmod(super.a);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__xmod(a).a;
  sink(r);
}

class Spctrl_1__xmod {
  final int a;

  Spctrl_1__xmod(this.a) {
    p('lib/lib/carrier.dart:26:3 Spctrl_1__xmod');
  }
}

class Sqctrl_1__xmod extends Spctrl_1__xmod {
  Sqctrl_1__xmod(super.a);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__xmod(a).a;
  sink(r);
}

class Spflow_superformal_arg_field_string__xmod {
  final String a;

  Spflow_superformal_arg_field_string__xmod(this.a) {
    p('lib/lib/carrier.dart:46:3 Spflow_superformal_arg_field_string__xmod');
  }
}

class Sqflow_superformal_arg_field_string__xmod extends Spflow_superformal_arg_field_string__xmod {
  Sqflow_superformal_arg_field_string__xmod(super.a);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:55:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__xmod(a).a;
  sinkString(r);
}

class Spctrl_2__xmod {
  final String a;

  Spctrl_2__xmod(this.a) {
    p('lib/lib/carrier.dart:66:3 Spctrl_2__xmod');
  }
}

class Sqctrl_2__xmod extends Spctrl_2__xmod {
  Sqctrl_2__xmod(super.a);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:75:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__xmod(a).a;
  sinkString(r);
}
