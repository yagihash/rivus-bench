import 'package:rivus_bench_rt/rt.dart';

class Ptflow_generative_arg_field__xmod {
  final int w;

  Ptflow_generative_arg_field__xmod(int v) : w = v {
    p('lib/lib/carrier.dart:6:3 Ptflow_generative_arg_field__xmod');
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__xmod(a).w;
  sink(r);
}

class Ptctrl_1__xmod {
  final int w;

  Ptctrl_1__xmod(int v) : w = v {
    p('lib/lib/carrier.dart:22:3 Ptctrl_1__xmod');
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__xmod(a).w;
  sink(r);
}

class Ptflow_generative_arg_field_string__xmod {
  final String w;

  Ptflow_generative_arg_field_string__xmod(String v) : w = v {
    p('lib/lib/carrier.dart:38:3 Ptflow_generative_arg_field_string__xmod');
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__xmod(a).w;
  sinkString(r);
}

class Ptctrl_2__xmod {
  final String w;

  Ptctrl_2__xmod(String v) : w = v {
    p('lib/lib/carrier.dart:54:3 Ptctrl_2__xmod');
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ptctrl_2__xmod(a).w;
  sinkString(r);
}
