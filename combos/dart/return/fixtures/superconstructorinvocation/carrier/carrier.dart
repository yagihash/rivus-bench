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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__pkg(a).a;
  return r;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__pkg(a).a;
  return r;
}
