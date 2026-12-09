import 'package:rivus_bench_rt/rt.dart';

class Kflow_const_arg_getter__xmod {
  final int a;
  final int b;
  const Kflow_const_arg_getter__xmod(this.a) : b = 0;

  int get sum {
    p('lib/lib/carrier.dart:8:11 Kflow_const_arg_getter__xmod.sum');
    return a + b;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__xmod(a).sum;
  sink(r);
}

class Kctrl_1__xmod {
  final int a;
  final int b;
  const Kctrl_1__xmod(this.a) : b = 0;

  int get sum {
    p('lib/lib/carrier.dart:27:11 Kctrl_1__xmod.sum');
    return a + b;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__xmod(a).sum;
  sink(r);
}

class Kflow_const_arg_getter_string__xmod {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__xmod(this.a) : b = "";

  String get sum {
    p('lib/lib/carrier.dart:46:14 Kflow_const_arg_getter_string__xmod.sum');
    return a + b;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:52:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__xmod(a).sum;
  sinkString(r);
}

class Kctrl_2__xmod {
  final String a;
  final String b;
  const Kctrl_2__xmod(this.a) : b = "";

  String get sum {
    p('lib/lib/carrier.dart:65:14 Kctrl_2__xmod.sum');
    return a + b;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:71:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__xmod(a).sum;
  sinkString(r);
}
