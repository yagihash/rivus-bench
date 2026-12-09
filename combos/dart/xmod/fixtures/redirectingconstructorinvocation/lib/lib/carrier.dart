import 'package:rivus_bench_rt/rt.dart';

class Rcflow_redirect_arg_field__xmod {
  final int b;

  Rcflow_redirect_arg_field__xmod(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__xmod.named(int y) : b = y {
    p('lib/lib/carrier.dart:9:35 Rcflow_redirect_arg_field__xmod.named');
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__xmod(a).b;
  sink(r);
}

class Rcctrl_1__xmod {
  final int b;

  Rcctrl_1__xmod(int v)
      : this.named(v);

  Rcctrl_1__xmod.named(int y) : b = y {
    p('lib/lib/carrier.dart:28:18 Rcctrl_1__xmod.named');
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__xmod(a).b;
  sink(r);
}

class Rcflow_redirect_arg_field_string__xmod {
  final String b;

  Rcflow_redirect_arg_field_string__xmod(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__xmod.named(String y) : b = y {
    p('lib/lib/carrier.dart:47:42 Rcflow_redirect_arg_field_string__xmod.named');
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:52:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__xmod(a).b;
  sinkString(r);
}

class Rcctrl_2__xmod {
  final String b;

  Rcctrl_2__xmod(String v)
      : this.named(v);

  Rcctrl_2__xmod.named(String y) : b = y {
    p('lib/lib/carrier.dart:66:18 Rcctrl_2__xmod.named');
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:71:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__xmod(a).b;
  sinkString(r);
}
