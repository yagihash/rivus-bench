import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__call_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call_generic? next;
  int get v {
    p('fixture.dart:15:11 Fxflow_method_arg__call_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_method_arg__call_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:23:8 Fxflow_method_arg__call_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:27:7 Fxflow_method_arg__call_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:31:7 Fxflow_method_arg__call_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:35:7 Fxflow_method_arg__call_generic.call');
    return a;
  }
}

int ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:41:5 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:53:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_method_arg__call_generic() {
  p('fixture.dart:60:6 flow_method_arg__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__call_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call_iface? next;
  int get v {
    p('fixture.dart:72:11 Fxflow_method_arg__call_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Fxflow_method_arg__call_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:80:8 Fxflow_method_arg__call_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:84:7 Fxflow_method_arg__call_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:88:7 Fxflow_method_arg__call_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:92:7 Fxflow_method_arg__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:103:7 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__call_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:115:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_method_arg__call_iface() {
  p('fixture.dart:123:6 flow_method_arg__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__call_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call_closure? next;
  int get v {
    p('fixture.dart:135:11 Fxflow_method_arg__call_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:139:7 Fxflow_method_arg__call_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:143:8 Fxflow_method_arg__call_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:147:7 Fxflow_method_arg__call_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:151:7 Fxflow_method_arg__call_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:155:7 Fxflow_method_arg__call_closure.call');
    return a;
  }
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:161:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:164:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__call_closure();
    o.f = b;
    final r = o.addf(a);
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_method_arg__call_closure() {
  p('fixture.dart:178:6 flow_method_arg__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__generic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_call? next;
  int get v {
    p('fixture.dart:190:11 Fxflow_method_arg__generic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:194:7 Fxflow_method_arg__generic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:198:8 Fxflow_method_arg__generic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:202:7 Fxflow_method_arg__generic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:206:7 Fxflow_method_arg__generic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:210:7 Fxflow_method_arg__generic_call.call');
    return a;
  }
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:216:5 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__generic_call() {
  p('fixture.dart:227:6 flow_method_arg__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:234:5 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallEGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Fxflow_method_arg__generic_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_iface? next;
  int get v {
    p('fixture.dart:247:11 Fxflow_method_arg__generic_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:251:7 Fxflow_method_arg__generic_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:255:8 Fxflow_method_arg__generic_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:259:7 Fxflow_method_arg__generic_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:263:7 Fxflow_method_arg__generic_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:267:7 Fxflow_method_arg__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  int run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:278:7 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__generic_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void flow_method_arg__generic_iface() {
  p('fixture.dart:290:6 flow_method_arg__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:297:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Fxflow_method_arg__generic_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_closure? next;
  int get v {
    p('fixture.dart:311:11 Fxflow_method_arg__generic_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:315:7 Fxflow_method_arg__generic_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:319:8 Fxflow_method_arg__generic_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:323:7 Fxflow_method_arg__generic_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:327:7 Fxflow_method_arg__generic_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:331:7 Fxflow_method_arg__generic_closure.call');
    return a;
  }
}

void flow_method_arg__generic_closure() {
  p('fixture.dart:337:6 flow_method_arg__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:344:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:348:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__generic_closure();
    o.f = b;
    final r = o.addf(a);
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Fxflow_method_arg__iface_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_call? next;
  int get v {
    p('fixture.dart:367:11 Fxflow_method_arg__iface_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:371:7 Fxflow_method_arg__iface_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:375:8 Fxflow_method_arg__iface_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:379:7 Fxflow_method_arg__iface_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:383:7 Fxflow_method_arg__iface_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:387:7 Fxflow_method_arg__iface_call.call');
    return a;
  }
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:393:5 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__iface_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:409:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_method_arg__iface_call() {
  p('fixture.dart:417:6 flow_method_arg__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__iface_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_generic? next;
  int get v {
    p('fixture.dart:430:11 Fxflow_method_arg__iface_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:434:7 Fxflow_method_arg__iface_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:438:8 Fxflow_method_arg__iface_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:442:7 Fxflow_method_arg__iface_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:446:7 Fxflow_method_arg__iface_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:450:7 Fxflow_method_arg__iface_generic.call');
    return a;
  }
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:456:5 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__iface_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:473:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_method_arg__iface_generic() {
  p('fixture.dart:481:6 flow_method_arg__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__iface_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_closure? next;
  int get v {
    p('fixture.dart:494:11 Fxflow_method_arg__iface_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:498:7 Fxflow_method_arg__iface_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:502:8 Fxflow_method_arg__iface_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:506:7 Fxflow_method_arg__iface_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:510:7 Fxflow_method_arg__iface_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:514:7 Fxflow_method_arg__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerEIfaceClosure {
  int run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:525:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:528:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final o = Fxflow_method_arg__iface_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_method_arg__iface_closure() {
  p('fixture.dart:543:6 flow_method_arg__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__closure_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_call? next;
  int get v {
    p('fixture.dart:556:11 Fxflow_method_arg__closure_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:560:7 Fxflow_method_arg__closure_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:564:8 Fxflow_method_arg__closure_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:568:7 Fxflow_method_arg__closure_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:572:7 Fxflow_method_arg__closure_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:576:7 Fxflow_method_arg__closure_call.call');
    return a;
  }
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:582:5 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__closure_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__closure_call() {
  p('fixture.dart:593:6 flow_method_arg__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:596:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__closure_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_generic? next;
  int get v {
    p('fixture.dart:611:11 Fxflow_method_arg__closure_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:615:7 Fxflow_method_arg__closure_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:619:8 Fxflow_method_arg__closure_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:623:7 Fxflow_method_arg__closure_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:627:7 Fxflow_method_arg__closure_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:631:7 Fxflow_method_arg__closure_generic.call');
    return a;
  }
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:637:5 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__closure_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__closure_generic() {
  p('fixture.dart:649:6 flow_method_arg__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:652:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__closure_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_iface? next;
  int get v {
    p('fixture.dart:667:11 Fxflow_method_arg__closure_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:671:7 Fxflow_method_arg__closure_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:675:8 Fxflow_method_arg__closure_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:679:7 Fxflow_method_arg__closure_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:683:7 Fxflow_method_arg__closure_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:687:7 Fxflow_method_arg__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  int run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:698:7 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void flow_method_arg__closure_iface() {
  p('fixture.dart:710:6 flow_method_arg__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:713:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__field_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field_closure? next;
  int get v {
    p('fixture.dart:729:11 Fxflow_method_arg__field_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:733:7 Fxflow_method_arg__field_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:737:8 Fxflow_method_arg__field_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:741:7 Fxflow_method_arg__field_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:745:7 Fxflow_method_arg__field_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:749:7 Fxflow_method_arg__field_closure.call');
    return a;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:758:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:761:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final o = Fxflow_method_arg__field_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_method_arg__field_closure() {
  p('fixture.dart:776:6 flow_method_arg__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_method_arg__closure_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_field? next;
  int get v {
    p('fixture.dart:790:11 Fxflow_method_arg__closure_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:794:7 Fxflow_method_arg__closure_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:798:8 Fxflow_method_arg__closure_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:802:7 Fxflow_method_arg__closure_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:806:7 Fxflow_method_arg__closure_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:810:7 Fxflow_method_arg__closure_field.call');
    return a;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:819:8 CtxBoxEClosureFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure_field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

void flow_method_arg__closure_field() {
  p('fixture.dart:831:6 flow_method_arg__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:834:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__field_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field_iface? next;
  int get v {
    p('fixture.dart:851:11 Fxflow_method_arg__field_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:855:7 Fxflow_method_arg__field_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:859:8 Fxflow_method_arg__field_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:863:7 Fxflow_method_arg__field_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:867:7 Fxflow_method_arg__field_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:871:7 Fxflow_method_arg__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  int run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:882:7 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__field_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:897:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_method_arg__field_iface() {
  p('fixture.dart:906:6 flow_method_arg__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_method_arg__iface_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_field? next;
  int get v {
    p('fixture.dart:920:11 Fxflow_method_arg__iface_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:924:7 Fxflow_method_arg__iface_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:928:8 Fxflow_method_arg__iface_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:932:7 Fxflow_method_arg__iface_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:936:7 Fxflow_method_arg__iface_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:940:7 Fxflow_method_arg__iface_field.call');
    return a;
  }
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:949:8 CtxBoxEIfaceFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface_field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:966:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_method_arg__iface_field() {
  p('fixture.dart:976:6 flow_method_arg__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__closure_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_closure? next;
  int get v {
    p('fixture.dart:989:11 Fxflow_method_arg__closure_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:993:7 Fxflow_method_arg__closure_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:997:8 Fxflow_method_arg__closure_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1001:7 Fxflow_method_arg__closure_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1005:7 Fxflow_method_arg__closure_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1009:7 Fxflow_method_arg__closure_closure.call');
    return a;
  }
}

void flow_method_arg__closure_closure() {
  p('fixture.dart:1015:6 flow_method_arg__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1018:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1021:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final o = Fxflow_method_arg__closure_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_method_arg__iface_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_iface? next;
  int get v {
    p('fixture.dart:1043:11 Fxflow_method_arg__iface_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1047:7 Fxflow_method_arg__iface_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1051:8 Fxflow_method_arg__iface_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1055:7 Fxflow_method_arg__iface_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1059:7 Fxflow_method_arg__iface_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1063:7 Fxflow_method_arg__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  int run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1074:7 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1091:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_method_arg__iface_iface() {
  p('fixture.dart:1100:6 flow_method_arg__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_method_arg__generic_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_generic? next;
  int get v {
    p('fixture.dart:1113:11 Fxflow_method_arg__generic_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1117:7 Fxflow_method_arg__generic_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1121:8 Fxflow_method_arg__generic_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1125:7 Fxflow_method_arg__generic_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1129:7 Fxflow_method_arg__generic_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1133:7 Fxflow_method_arg__generic_generic.call');
    return a;
  }
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1139:5 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void flow_method_arg__generic_generic() {
  p('fixture.dart:1151:6 flow_method_arg__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1158:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

class Fxctrl_1__call_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_generic? next;
  int get v {
    p('fixture.dart:1171:11 Fxctrl_1__call_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1175:7 Fxctrl_1__call_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1179:8 Fxctrl_1__call_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1183:7 Fxctrl_1__call_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1187:7 Fxctrl_1__call_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1191:7 Fxctrl_1__call_generic.call');
    return a;
  }
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1197:5 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:1209:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:1216:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

class Fxctrl_1__call_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_iface? next;
  int get v {
    p('fixture.dart:1228:11 Fxctrl_1__call_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1232:7 Fxctrl_1__call_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1236:8 Fxctrl_1__call_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1240:7 Fxctrl_1__call_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1244:7 Fxctrl_1__call_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1248:7 Fxctrl_1__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1259:7 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__call_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:1271:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:1279:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

class Fxctrl_1__call_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_closure? next;
  int get v {
    p('fixture.dart:1291:11 Fxctrl_1__call_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1295:7 Fxctrl_1__call_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1299:8 Fxctrl_1__call_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1303:7 Fxctrl_1__call_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1307:7 Fxctrl_1__call_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1311:7 Fxctrl_1__call_closure.call');
    return a;
  }
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:1317:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1320:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__call_closure();
    o.f = b;
    final r = o.addf(a);
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:1334:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_call? next;
  int get v {
    p('fixture.dart:1346:11 Fxctrl_1__generic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1350:7 Fxctrl_1__generic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1354:8 Fxctrl_1__generic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1358:7 Fxctrl_1__generic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1362:7 Fxctrl_1__generic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1366:7 Fxctrl_1__generic_call.call');
    return a;
  }
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:1372:5 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__generic_call() {
  p('fixture.dart:1383:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:1390:5 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallCGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Fxctrl_1__generic_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_iface? next;
  int get v {
    p('fixture.dart:1403:11 Fxctrl_1__generic_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1407:7 Fxctrl_1__generic_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1411:8 Fxctrl_1__generic_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1415:7 Fxctrl_1__generic_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1419:7 Fxctrl_1__generic_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1423:7 Fxctrl_1__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  int run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1434:7 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__generic_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:1446:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:1453:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Fxctrl_1__generic_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_closure? next;
  int get v {
    p('fixture.dart:1467:11 Fxctrl_1__generic_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1471:7 Fxctrl_1__generic_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1475:8 Fxctrl_1__generic_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1479:7 Fxctrl_1__generic_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1483:7 Fxctrl_1__generic_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1487:7 Fxctrl_1__generic_closure.call');
    return a;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:1493:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:1500:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1504:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__generic_closure();
    o.f = b;
    final r = o.addf(a);
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Fxctrl_1__iface_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_call? next;
  int get v {
    p('fixture.dart:1523:11 Fxctrl_1__iface_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1527:7 Fxctrl_1__iface_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1531:8 Fxctrl_1__iface_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1535:7 Fxctrl_1__iface_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1539:7 Fxctrl_1__iface_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1543:7 Fxctrl_1__iface_call.call');
    return a;
  }
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:1549:5 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__iface_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:1565:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:1573:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__iface_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_generic? next;
  int get v {
    p('fixture.dart:1586:11 Fxctrl_1__iface_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1590:7 Fxctrl_1__iface_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1594:8 Fxctrl_1__iface_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1598:7 Fxctrl_1__iface_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1602:7 Fxctrl_1__iface_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1606:7 Fxctrl_1__iface_generic.call');
    return a;
  }
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1612:5 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__iface_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:1629:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1637:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__iface_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_closure? next;
  int get v {
    p('fixture.dart:1650:11 Fxctrl_1__iface_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1654:7 Fxctrl_1__iface_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1658:8 Fxctrl_1__iface_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1662:7 Fxctrl_1__iface_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1666:7 Fxctrl_1__iface_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1670:7 Fxctrl_1__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerCIfaceClosure {
  int run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:1681:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1684:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final o = Fxctrl_1__iface_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1699:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__closure_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_call? next;
  int get v {
    p('fixture.dart:1712:11 Fxctrl_1__closure_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1716:7 Fxctrl_1__closure_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1720:8 Fxctrl_1__closure_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1724:7 Fxctrl_1__closure_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1728:7 Fxctrl_1__closure_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1732:7 Fxctrl_1__closure_call.call');
    return a;
  }
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1738:5 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__closure_call();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__closure_call() {
  p('fixture.dart:1749:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1752:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__closure_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_generic? next;
  int get v {
    p('fixture.dart:1767:11 Fxctrl_1__closure_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1771:7 Fxctrl_1__closure_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1775:8 Fxctrl_1__closure_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1779:7 Fxctrl_1__closure_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1783:7 Fxctrl_1__closure_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1787:7 Fxctrl_1__closure_generic.call');
    return a;
  }
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1793:5 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__closure_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1805:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1808:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__closure_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_iface? next;
  int get v {
    p('fixture.dart:1823:11 Fxctrl_1__closure_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1827:7 Fxctrl_1__closure_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1831:8 Fxctrl_1__closure_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1835:7 Fxctrl_1__closure_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1839:7 Fxctrl_1__closure_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1843:7 Fxctrl_1__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  int run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1854:7 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1866:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1869:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__field_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field_closure? next;
  int get v {
    p('fixture.dart:1885:11 Fxctrl_1__field_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1889:7 Fxctrl_1__field_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1893:8 Fxctrl_1__field_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1897:7 Fxctrl_1__field_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1901:7 Fxctrl_1__field_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1905:7 Fxctrl_1__field_closure.call');
    return a;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1914:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1917:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final o = Fxctrl_1__field_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:1932:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__closure_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_field? next;
  int get v {
    p('fixture.dart:1946:11 Fxctrl_1__closure_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1950:7 Fxctrl_1__closure_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1954:8 Fxctrl_1__closure_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1958:7 Fxctrl_1__closure_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1962:7 Fxctrl_1__closure_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1966:7 Fxctrl_1__closure_field.call');
    return a;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1975:8 CtxBoxCClosureFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure_field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:1987:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1990:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__field_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field_iface? next;
  int get v {
    p('fixture.dart:2007:11 Fxctrl_1__field_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2011:7 Fxctrl_1__field_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2015:8 Fxctrl_1__field_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2019:7 Fxctrl_1__field_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2023:7 Fxctrl_1__field_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2027:7 Fxctrl_1__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  int run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:2038:7 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:2053:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:2062:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__iface_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_field? next;
  int get v {
    p('fixture.dart:2076:11 Fxctrl_1__iface_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2080:7 Fxctrl_1__iface_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2084:8 Fxctrl_1__iface_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2088:7 Fxctrl_1__iface_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2092:7 Fxctrl_1__iface_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2096:7 Fxctrl_1__iface_field.call');
    return a;
  }
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:2105:8 CtxBoxCIfaceFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface_field();
    o.f = b;
    final r = o.addf(a);
    this.f = r;
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:2122:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:2132:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__closure_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_closure? next;
  int get v {
    p('fixture.dart:2145:11 Fxctrl_1__closure_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2149:7 Fxctrl_1__closure_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2153:8 Fxctrl_1__closure_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2157:7 Fxctrl_1__closure_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2161:7 Fxctrl_1__closure_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2165:7 Fxctrl_1__closure_closure.call');
    return a;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:2171:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:2174:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2177:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final o = Fxctrl_1__closure_closure();
      o.f = b;
      final r = o.addf(a);
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_iface? next;
  int get v {
    p('fixture.dart:2199:11 Fxctrl_1__iface_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2203:7 Fxctrl_1__iface_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2207:8 Fxctrl_1__iface_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2211:7 Fxctrl_1__iface_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2215:7 Fxctrl_1__iface_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2219:7 Fxctrl_1__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  int run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:2230:7 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface_iface();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:2247:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:2256:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__generic_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_generic? next;
  int get v {
    p('fixture.dart:2269:11 Fxctrl_1__generic_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2273:7 Fxctrl_1__generic_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2277:8 Fxctrl_1__generic_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2281:7 Fxctrl_1__generic_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2285:7 Fxctrl_1__generic_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2289:7 Fxctrl_1__generic_generic.call');
    return a;
  }
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:2295:5 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic_generic();
  o.f = b;
  final r = o.addf(a);
  return r;
}

void ctrl_1__generic_generic() {
  p('fixture.dart:2307:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:2314:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call_generic': flow_method_arg__call_generic, 'flow_method_arg__call_iface': flow_method_arg__call_iface, 'flow_method_arg__call_closure': flow_method_arg__call_closure, 'flow_method_arg__generic_call': flow_method_arg__generic_call, 'flow_method_arg__generic_iface': flow_method_arg__generic_iface, 'flow_method_arg__generic_closure': flow_method_arg__generic_closure, 'flow_method_arg__iface_call': flow_method_arg__iface_call, 'flow_method_arg__iface_generic': flow_method_arg__iface_generic, 'flow_method_arg__iface_closure': flow_method_arg__iface_closure, 'flow_method_arg__closure_call': flow_method_arg__closure_call, 'flow_method_arg__closure_generic': flow_method_arg__closure_generic, 'flow_method_arg__closure_iface': flow_method_arg__closure_iface, 'flow_method_arg__field_closure': flow_method_arg__field_closure, 'flow_method_arg__closure_field': flow_method_arg__closure_field, 'flow_method_arg__field_iface': flow_method_arg__field_iface, 'flow_method_arg__iface_field': flow_method_arg__iface_field, 'flow_method_arg__closure_closure': flow_method_arg__closure_closure, 'flow_method_arg__iface_iface': flow_method_arg__iface_iface, 'flow_method_arg__generic_generic': flow_method_arg__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
