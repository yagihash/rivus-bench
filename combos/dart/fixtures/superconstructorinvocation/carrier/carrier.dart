import 'package:rivus_bench_rt/rt.dart';

class Sbflow_super_call_arg_field__pkg {
  final int a;

  Sbflow_super_call_arg_field__pkg(this.a) {
    p('carrier/carrier.dart:6:3 Sbflow_super_call_arg_field__pkg');
  }
}

class Sdflow_super_call_arg_field__pkg extends Sbflow_super_call_arg_field__pkg {
  Sdflow_super_call_arg_field__pkg(int v)
      : super(v);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__pkg(a).a;
  sink(r);
}

class Sbctrl_1__pkg {
  final int a;

  Sbctrl_1__pkg(this.a) {
    p('carrier/carrier.dart:27:3 Sbctrl_1__pkg');
  }
}

class Sdctrl_1__pkg extends Sbctrl_1__pkg {
  Sdctrl_1__pkg(int v)
      : super(v);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__pkg(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field_string__pkg {
  final String a;

  Sbflow_super_call_arg_field_string__pkg(this.a) {
    p('carrier/carrier.dart:48:3 Sbflow_super_call_arg_field_string__pkg');
  }
}

class Sdflow_super_call_arg_field_string__pkg extends Sbflow_super_call_arg_field_string__pkg {
  Sdflow_super_call_arg_field_string__pkg(String v)
      : super(v);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:58:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__pkg(a).a;
  sinkString(r);
}

class Sbctrl_2__pkg {
  final String a;

  Sbctrl_2__pkg(this.a) {
    p('carrier/carrier.dart:69:3 Sbctrl_2__pkg');
  }
}

class Sdctrl_2__pkg extends Sbctrl_2__pkg {
  Sdctrl_2__pkg(String v)
      : super(v);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:79:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__pkg(a).a;
  sinkString(r);
}
