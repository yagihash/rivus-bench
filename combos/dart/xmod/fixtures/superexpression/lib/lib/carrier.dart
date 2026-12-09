import 'package:rivus_bench_rt/rt.dart';

class Upflow_super_method_arg__xmod {
  int pass(int x) {
    p('lib/lib/carrier.dart:4:7 Upflow_super_method_arg__xmod.pass');
    return x;
  }
}
class Downflow_super_method_arg__xmod extends Upflow_super_method_arg__xmod {
  @override
  int pass(int x) {
    p('lib/lib/carrier.dart:11:7 Downflow_super_method_arg__xmod.pass');
    return super.pass(x);
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__xmod();
  final r = o.pass(a);
  sink(r);
}

class Upctrl_1__xmod {
  int pass(int x) {
    p('lib/lib/carrier.dart:27:7 Upctrl_1__xmod.pass');
    return x;
  }
}
class Downctrl_1__xmod extends Upctrl_1__xmod {
  @override
  int pass(int x) {
    p('lib/lib/carrier.dart:34:7 Downctrl_1__xmod.pass');
    return super.pass(x);
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__xmod();
  final r = o.pass(a);
  sink(r);
}

class Upflow_super_method_arg_string__xmod {
  String pass(String x) {
    p('lib/lib/carrier.dart:50:10 Upflow_super_method_arg_string__xmod.pass');
    return x;
  }
}
class Downflow_super_method_arg_string__xmod extends Upflow_super_method_arg_string__xmod {
  @override
  String pass(String x) {
    p('lib/lib/carrier.dart:57:10 Downflow_super_method_arg_string__xmod.pass');
    return super.pass(x);
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_super_method_arg_string__xmod();
  final r = o.pass(a);
  sinkString(r);
}

class Upctrl_2__xmod {
  String pass(String x) {
    p('lib/lib/carrier.dart:73:10 Upctrl_2__xmod.pass');
    return x;
  }
}
class Downctrl_2__xmod extends Upctrl_2__xmod {
  @override
  String pass(String x) {
    p('lib/lib/carrier.dart:80:10 Downctrl_2__xmod.pass');
    return super.pass(x);
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:86:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__xmod();
  final r = o.pass(a);
  sinkString(r);
}
