import 'package:rivus_bench_rt/rt.dart';

class Bsflow_mixin_on_super_arg__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:4:7 Bsflow_mixin_on_super_arg__xmod.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__xmod on Bsflow_mixin_on_super_arg__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:11:7 Moflow_mixin_on_super_arg__xmod.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__xmod extends Bsflow_mixin_on_super_arg__xmod with Moflow_mixin_on_super_arg__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__xmod();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:29:7 Bsctrl_1__xmod.pass');
    return v;
  }
}

mixin Moctrl_1__xmod on Bsctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:36:7 Moctrl_1__xmod.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__xmod extends Bsctrl_1__xmod with Moctrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:44:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__xmod();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_mixin_on_super_arg_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:54:10 Bsflow_mixin_on_super_arg_string__xmod.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__xmod on Bsflow_mixin_on_super_arg_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:61:10 Moflow_mixin_on_super_arg_string__xmod.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__xmod extends Bsflow_mixin_on_super_arg_string__xmod with Moflow_mixin_on_super_arg_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:69:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__xmod();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:79:10 Bsctrl_2__xmod.pass');
    return v;
  }
}

mixin Moctrl_2__xmod on Bsctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:86:10 Moctrl_2__xmod.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__xmod extends Bsctrl_2__xmod with Moctrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:94:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__xmod();
  final r = h.pass(a);
  sinkString(r);
}
