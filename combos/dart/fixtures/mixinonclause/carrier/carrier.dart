import 'package:rivus_bench_rt/rt.dart';

class Bsflow_mixin_on_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Bsflow_mixin_on_super_arg__pkg.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__pkg on Bsflow_mixin_on_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:11:7 Moflow_mixin_on_super_arg__pkg.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__pkg extends Bsflow_mixin_on_super_arg__pkg with Moflow_mixin_on_super_arg__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__pkg();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:29:7 Bsctrl_1__pkg.pass');
    return v;
  }
}

mixin Moctrl_1__pkg on Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:36:7 Moctrl_1__pkg.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__pkg extends Bsctrl_1__pkg with Moctrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:44:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__pkg();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_mixin_on_super_arg_string__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:54:10 Bsflow_mixin_on_super_arg_string__pkg.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__pkg on Bsflow_mixin_on_super_arg_string__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:61:10 Moflow_mixin_on_super_arg_string__pkg.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__pkg extends Bsflow_mixin_on_super_arg_string__pkg with Moflow_mixin_on_super_arg_string__pkg {}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:69:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__pkg();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:79:10 Bsctrl_2__pkg.pass');
    return v;
  }
}

mixin Moctrl_2__pkg on Bsctrl_2__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:86:10 Moctrl_2__pkg.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__pkg extends Bsctrl_2__pkg with Moctrl_2__pkg {}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:94:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__pkg();
  final r = h.pass(a);
  sinkString(r);
}
