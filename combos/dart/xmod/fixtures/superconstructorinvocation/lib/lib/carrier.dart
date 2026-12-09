import 'package:rivus_bench_rt/rt.dart';

class Sbflow_super_call_arg_field__xmod {
  final int a;

  Sbflow_super_call_arg_field__xmod(this.a) {
    p('lib/lib/carrier.dart:6:3 Sbflow_super_call_arg_field__xmod');
  }
}

class Sdflow_super_call_arg_field__xmod extends Sbflow_super_call_arg_field__xmod {
  Sdflow_super_call_arg_field__xmod(int v)
      : super(v);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__xmod(a).a;
  sink(r);
}

class Sbctrl_1__xmod {
  final int a;

  Sbctrl_1__xmod(this.a) {
    p('lib/lib/carrier.dart:27:3 Sbctrl_1__xmod');
  }
}

class Sdctrl_1__xmod extends Sbctrl_1__xmod {
  Sdctrl_1__xmod(int v)
      : super(v);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__xmod(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field_string__xmod {
  final String a;

  Sbflow_super_call_arg_field_string__xmod(this.a) {
    p('lib/lib/carrier.dart:48:3 Sbflow_super_call_arg_field_string__xmod');
  }
}

class Sdflow_super_call_arg_field_string__xmod extends Sbflow_super_call_arg_field_string__xmod {
  Sdflow_super_call_arg_field_string__xmod(String v)
      : super(v);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:58:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__xmod(a).a;
  sinkString(r);
}

class Sbctrl_2__xmod {
  final String a;

  Sbctrl_2__xmod(this.a) {
    p('lib/lib/carrier.dart:69:3 Sbctrl_2__xmod');
  }
}

class Sdctrl_2__xmod extends Sbctrl_2__xmod {
  Sdctrl_2__xmod(String v)
      : super(v);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:79:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__xmod(a).a;
  sinkString(r);
}
