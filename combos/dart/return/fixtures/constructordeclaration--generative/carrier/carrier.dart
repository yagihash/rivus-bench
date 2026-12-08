import 'package:rivus_bench_rt/rt.dart';

class Ptflow_generative_arg_field__pkg {
  final int w;

  Ptflow_generative_arg_field__pkg(int v) : w = v {
    p('carrier/carrier.dart:6:3 Ptflow_generative_arg_field__pkg');
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__pkg(a).w;
  return r;
}

class Ptctrl_1__pkg {
  final int w;

  Ptctrl_1__pkg(int v) : w = v {
    p('carrier/carrier.dart:22:3 Ptctrl_1__pkg');
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__pkg(a).w;
  return r;
}
