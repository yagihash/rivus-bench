import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__call? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_implicit_call_arg_result__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_implicit_call_arg_result__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_implicit_call_arg_result__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_implicit_call_arg_result__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_implicit_call_arg_result__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_implicit_call_arg_result__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:41:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__call();
  final r = o(a);
  sink(r);
}

void flow_implicit_call_arg_result__call() {
  p('fixture.dart:50:6 flow_implicit_call_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_implicit_call_arg_result__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__generic? next;
  int get v {
    p('fixture.dart:61:11 Fxflow_implicit_call_arg_result__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:65:7 Fxflow_implicit_call_arg_result__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:69:8 Fxflow_implicit_call_arg_result__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:73:7 Fxflow_implicit_call_arg_result__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:77:7 Fxflow_implicit_call_arg_result__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:81:7 Fxflow_implicit_call_arg_result__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result__generic() {
  p('fixture.dart:87:6 flow_implicit_call_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:93:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__generic();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__closure? next;
  int get v {
    p('fixture.dart:108:11 Fxflow_implicit_call_arg_result__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:112:7 Fxflow_implicit_call_arg_result__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:116:8 Fxflow_implicit_call_arg_result__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:120:7 Fxflow_implicit_call_arg_result__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:124:7 Fxflow_implicit_call_arg_result__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:128:7 Fxflow_implicit_call_arg_result__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result__closure() {
  p('fixture.dart:134:6 flow_implicit_call_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:137:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__closure();
    final r = o(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_implicit_call_arg_result__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__iface? next;
  int get v {
    p('fixture.dart:153:11 Fxflow_implicit_call_arg_result__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:157:7 Fxflow_implicit_call_arg_result__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:161:8 Fxflow_implicit_call_arg_result__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:165:7 Fxflow_implicit_call_arg_result__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:169:7 Fxflow_implicit_call_arg_result__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:173:7 Fxflow_implicit_call_arg_result__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:184:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__iface();
    final r = o(a);
    sink(r);
  }
}

void flow_implicit_call_arg_result__iface() {
  p('fixture.dart:194:6 flow_implicit_call_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_implicit_call_arg_result__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__field? next;
  int get v {
    p('fixture.dart:206:11 Fxflow_implicit_call_arg_result__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:210:7 Fxflow_implicit_call_arg_result__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:214:8 Fxflow_implicit_call_arg_result__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:218:7 Fxflow_implicit_call_arg_result__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:222:7 Fxflow_implicit_call_arg_result__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:226:7 Fxflow_implicit_call_arg_result__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_implicit_call_arg_result__field() {
  p('fixture.dart:236:6 flow_implicit_call_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__field();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__elem? next;
  int get v {
    p('fixture.dart:254:11 Fxflow_implicit_call_arg_result__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:258:7 Fxflow_implicit_call_arg_result__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:262:8 Fxflow_implicit_call_arg_result__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:266:7 Fxflow_implicit_call_arg_result__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:270:7 Fxflow_implicit_call_arg_result__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:274:7 Fxflow_implicit_call_arg_result__elem.call');
    return a;
  }
}

void flow_implicit_call_arg_result__elem() {
  p('fixture.dart:280:6 flow_implicit_call_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__elem();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:297:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:301:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:305:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:309:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:313:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:317:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:323:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final r = o(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:332:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:351:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:355:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:359:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:363:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:369:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:375:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:390:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:394:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:398:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:402:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:406:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:410:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:416:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:419:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final r = o(a);
    sink(r);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface? next;
  int get v {
    p('fixture.dart:435:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:439:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:443:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:447:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:451:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:455:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:466:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final r = o(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:476:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field? next;
  int get v {
    p('fixture.dart:488:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:492:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:496:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:500:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:504:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:508:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:518:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:536:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:540:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:544:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:548:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:552:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:556:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:562:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final r = o(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__call': flow_implicit_call_arg_result__call, 'flow_implicit_call_arg_result__generic': flow_implicit_call_arg_result__generic, 'flow_implicit_call_arg_result__closure': flow_implicit_call_arg_result__closure, 'flow_implicit_call_arg_result__iface': flow_implicit_call_arg_result__iface, 'flow_implicit_call_arg_result__field': flow_implicit_call_arg_result__field, 'flow_implicit_call_arg_result__elem': flow_implicit_call_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
