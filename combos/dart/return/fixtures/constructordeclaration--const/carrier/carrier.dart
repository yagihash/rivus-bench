import 'package:rivus_bench_rt/rt.dart';

class Kflow_const_arg_getter__pkg {
  final int a;
  final int b;
  const Kflow_const_arg_getter__pkg(this.a) : b = 0;

  int get sum {
    p('carrier/carrier.dart:8:11 Kflow_const_arg_getter__pkg.sum');
    return a + b;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__pkg(a).sum;
  return r;
}

class Kctrl_1__pkg {
  final int a;
  final int b;
  const Kctrl_1__pkg(this.a) : b = 0;

  int get sum {
    p('carrier/carrier.dart:27:11 Kctrl_1__pkg.sum');
    return a + b;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__pkg(a).sum;
  return r;
}
