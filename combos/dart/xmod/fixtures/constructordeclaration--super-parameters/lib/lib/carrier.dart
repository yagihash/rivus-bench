import 'package:rivus_bench_rt/rt.dart';

class Baseflow_super_arg_field__xmod {
  final int a;
  final int b;
  Baseflow_super_arg_field__xmod(this.a, this.b);
}

class Derivedflow_super_arg_field__xmod extends Baseflow_super_arg_field__xmod {
  Derivedflow_super_arg_field__xmod(super.a, super.b);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__xmod(a, 0).a;
  sink(r);
}

class Basectrl_1__xmod {
  final int a;
  final int b;
  Basectrl_1__xmod(this.a, this.b);
}

class Derivedctrl_1__xmod extends Basectrl_1__xmod {
  Derivedctrl_1__xmod(super.a, super.b);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__xmod(a, 0).a;
  sink(r);
}

class Baseflow_super_arg_field_string__xmod {
  final String a;
  final String b;
  Baseflow_super_arg_field_string__xmod(this.a, this.b);
}

class Derivedflow_super_arg_field_string__xmod extends Baseflow_super_arg_field_string__xmod {
  Derivedflow_super_arg_field_string__xmod(super.a, super.b);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:49:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Derivedflow_super_arg_field_string__xmod(a, "").a;
  sinkString(r);
}

class Basectrl_2__xmod {
  final String a;
  final String b;
  Basectrl_2__xmod(this.a, this.b);
}

class Derivedctrl_2__xmod extends Basectrl_2__xmod {
  Derivedctrl_2__xmod(super.a, super.b);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:67:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Derivedctrl_2__xmod(a, "").a;
  sinkString(r);
}
