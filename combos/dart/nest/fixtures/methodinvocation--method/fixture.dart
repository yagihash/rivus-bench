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

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:41:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__call_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:53:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_method_arg__call_generic() {
  p('fixture.dart:59:6 flow_method_arg__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

class Fxflow_method_arg__call_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call_iface? next;
  int get v {
    p('fixture.dart:70:11 Fxflow_method_arg__call_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:74:7 Fxflow_method_arg__call_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:78:8 Fxflow_method_arg__call_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:82:7 Fxflow_method_arg__call_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:86:7 Fxflow_method_arg__call_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:90:7 Fxflow_method_arg__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__call_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:113:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_method_arg__call_iface() {
  p('fixture.dart:120:6 flow_method_arg__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

class Fxflow_method_arg__call_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__call_closure? next;
  int get v {
    p('fixture.dart:131:11 Fxflow_method_arg__call_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:135:7 Fxflow_method_arg__call_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:139:8 Fxflow_method_arg__call_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:143:7 Fxflow_method_arg__call_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:147:7 Fxflow_method_arg__call_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:151:7 Fxflow_method_arg__call_closure.call');
    return a;
  }
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:157:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:160:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__call_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

void flow_method_arg__call_closure() {
  p('fixture.dart:173:6 flow_method_arg__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

class Fxflow_method_arg__generic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_call? next;
  int get v {
    p('fixture.dart:184:11 Fxflow_method_arg__generic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:188:7 Fxflow_method_arg__generic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:192:8 Fxflow_method_arg__generic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:196:7 Fxflow_method_arg__generic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:200:7 Fxflow_method_arg__generic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:204:7 Fxflow_method_arg__generic_call.call');
    return a;
  }
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:210:6 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__generic_call() {
  p('fixture.dart:221:6 flow_method_arg__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:227:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

class Fxflow_method_arg__generic_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_iface? next;
  int get v {
    p('fixture.dart:239:11 Fxflow_method_arg__generic_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:243:7 Fxflow_method_arg__generic_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:247:8 Fxflow_method_arg__generic_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:251:7 Fxflow_method_arg__generic_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:255:7 Fxflow_method_arg__generic_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:259:7 Fxflow_method_arg__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:270:8 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__generic_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void flow_method_arg__generic_iface() {
  p('fixture.dart:282:6 flow_method_arg__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:288:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxflow_method_arg__generic_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_closure? next;
  int get v {
    p('fixture.dart:301:11 Fxflow_method_arg__generic_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:305:7 Fxflow_method_arg__generic_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:309:8 Fxflow_method_arg__generic_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:313:7 Fxflow_method_arg__generic_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:317:7 Fxflow_method_arg__generic_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:321:7 Fxflow_method_arg__generic_closure.call');
    return a;
  }
}

void flow_method_arg__generic_closure() {
  p('fixture.dart:327:6 flow_method_arg__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:333:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:337:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__generic_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

class Fxflow_method_arg__iface_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_call? next;
  int get v {
    p('fixture.dart:355:11 Fxflow_method_arg__iface_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:359:7 Fxflow_method_arg__iface_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:363:8 Fxflow_method_arg__iface_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:367:7 Fxflow_method_arg__iface_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:371:7 Fxflow_method_arg__iface_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:375:7 Fxflow_method_arg__iface_call.call');
    return a;
  }
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:381:6 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__iface_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:397:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_method_arg__iface_call() {
  p('fixture.dart:404:6 flow_method_arg__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__iface_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_generic? next;
  int get v {
    p('fixture.dart:416:11 Fxflow_method_arg__iface_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:420:7 Fxflow_method_arg__iface_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:424:8 Fxflow_method_arg__iface_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:428:7 Fxflow_method_arg__iface_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:432:7 Fxflow_method_arg__iface_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:436:7 Fxflow_method_arg__iface_generic.call');
    return a;
  }
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:442:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__iface_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:459:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_method_arg__iface_generic() {
  p('fixture.dart:466:6 flow_method_arg__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__iface_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_closure? next;
  int get v {
    p('fixture.dart:478:11 Fxflow_method_arg__iface_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:482:7 Fxflow_method_arg__iface_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:486:8 Fxflow_method_arg__iface_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:490:7 Fxflow_method_arg__iface_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:494:7 Fxflow_method_arg__iface_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:498:7 Fxflow_method_arg__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:509:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:512:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final o = Fxflow_method_arg__iface_closure();
      o.f = b;
      final r = o.addf(a);
      sink(r);
    };
    ctxClIn();
  }
}

void flow_method_arg__iface_closure() {
  p('fixture.dart:526:6 flow_method_arg__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__closure_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_call? next;
  int get v {
    p('fixture.dart:538:11 Fxflow_method_arg__closure_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:542:7 Fxflow_method_arg__closure_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:546:8 Fxflow_method_arg__closure_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:550:7 Fxflow_method_arg__closure_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:554:7 Fxflow_method_arg__closure_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:558:7 Fxflow_method_arg__closure_call.call');
    return a;
  }
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:564:6 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__closure_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__closure_call() {
  p('fixture.dart:575:6 flow_method_arg__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:578:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg__closure_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_generic? next;
  int get v {
    p('fixture.dart:591:11 Fxflow_method_arg__closure_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:595:7 Fxflow_method_arg__closure_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:599:8 Fxflow_method_arg__closure_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:603:7 Fxflow_method_arg__closure_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:607:7 Fxflow_method_arg__closure_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:611:7 Fxflow_method_arg__closure_generic.call');
    return a;
  }
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:617:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__closure_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__closure_generic() {
  p('fixture.dart:629:6 flow_method_arg__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:632:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg__closure_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_iface? next;
  int get v {
    p('fixture.dart:645:11 Fxflow_method_arg__closure_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:649:7 Fxflow_method_arg__closure_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:653:8 Fxflow_method_arg__closure_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:657:7 Fxflow_method_arg__closure_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:661:7 Fxflow_method_arg__closure_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:665:7 Fxflow_method_arg__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  void run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:676:8 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void flow_method_arg__closure_iface() {
  p('fixture.dart:688:6 flow_method_arg__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:691:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg__field_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field_closure? next;
  int get v {
    p('fixture.dart:705:11 Fxflow_method_arg__field_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:709:7 Fxflow_method_arg__field_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:713:8 Fxflow_method_arg__field_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:717:7 Fxflow_method_arg__field_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:721:7 Fxflow_method_arg__field_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:725:7 Fxflow_method_arg__field_closure.call');
    return a;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_method_arg__field_closure() {
  p('fixture.dart:735:6 flow_method_arg__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:742:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__field_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

class Fxflow_method_arg__closure_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_field? next;
  int get v {
    p('fixture.dart:760:11 Fxflow_method_arg__closure_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:764:7 Fxflow_method_arg__closure_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:768:8 Fxflow_method_arg__closure_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:772:7 Fxflow_method_arg__closure_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:776:7 Fxflow_method_arg__closure_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:780:7 Fxflow_method_arg__closure_field.call');
    return a;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_method_arg__closure_field() {
  p('fixture.dart:790:6 flow_method_arg__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:793:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__closure_field();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_method_arg__field_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__field_iface? next;
  int get v {
    p('fixture.dart:815:11 Fxflow_method_arg__field_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:819:7 Fxflow_method_arg__field_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:823:8 Fxflow_method_arg__field_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:827:7 Fxflow_method_arg__field_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:831:7 Fxflow_method_arg__field_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:835:7 Fxflow_method_arg__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:846:8 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__field_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_method_arg__field_iface() {
  p('fixture.dart:862:6 flow_method_arg__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxflow_method_arg__iface_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_field? next;
  int get v {
    p('fixture.dart:878:11 Fxflow_method_arg__iface_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:882:7 Fxflow_method_arg__iface_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:886:8 Fxflow_method_arg__iface_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:890:7 Fxflow_method_arg__iface_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:894:7 Fxflow_method_arg__iface_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:898:7 Fxflow_method_arg__iface_field.call');
    return a;
  }
}

class CtxBoxEIfaceFieldIn {
  int f = 0;
}

abstract class CtxRunnerEIfaceField {
  void run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  void run(int ctxArg) {
    p('fixture.dart:913:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface_field();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void flow_method_arg__iface_field() {
  p('fixture.dart:929:6 flow_method_arg__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__closure_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__closure_closure? next;
  int get v {
    p('fixture.dart:941:11 Fxflow_method_arg__closure_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:945:7 Fxflow_method_arg__closure_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:949:8 Fxflow_method_arg__closure_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:953:7 Fxflow_method_arg__closure_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:957:7 Fxflow_method_arg__closure_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:961:7 Fxflow_method_arg__closure_closure.call');
    return a;
  }
}

void flow_method_arg__closure_closure() {
  p('fixture.dart:967:6 flow_method_arg__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:970:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:973:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final o = Fxflow_method_arg__closure_closure();
      o.f = b;
      final r = o.addf(a);
      sink(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Fxflow_method_arg__iface_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__iface_iface? next;
  int get v {
    p('fixture.dart:993:11 Fxflow_method_arg__iface_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:997:7 Fxflow_method_arg__iface_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1001:8 Fxflow_method_arg__iface_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1005:7 Fxflow_method_arg__iface_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1009:7 Fxflow_method_arg__iface_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1013:7 Fxflow_method_arg__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  void run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1024:8 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__iface_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:1041:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_method_arg__iface_iface() {
  p('fixture.dart:1049:6 flow_method_arg__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

class Fxflow_method_arg__generic_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__generic_generic? next;
  int get v {
    p('fixture.dart:1061:11 Fxflow_method_arg__generic_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1065:7 Fxflow_method_arg__generic_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1069:8 Fxflow_method_arg__generic_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1073:7 Fxflow_method_arg__generic_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1077:7 Fxflow_method_arg__generic_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1081:7 Fxflow_method_arg__generic_generic.call');
    return a;
  }
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1087:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__generic_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void flow_method_arg__generic_generic() {
  p('fixture.dart:1099:6 flow_method_arg__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1105:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

class Fxctrl_1__call_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_generic? next;
  int get v {
    p('fixture.dart:1117:11 Fxctrl_1__call_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1121:7 Fxctrl_1__call_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1125:8 Fxctrl_1__call_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1129:7 Fxctrl_1__call_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1133:7 Fxctrl_1__call_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1137:7 Fxctrl_1__call_generic.call');
    return a;
  }
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1143:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__call_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:1155:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:1161:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

class Fxctrl_1__call_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_iface? next;
  int get v {
    p('fixture.dart:1172:11 Fxctrl_1__call_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1176:7 Fxctrl_1__call_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1180:8 Fxctrl_1__call_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1184:7 Fxctrl_1__call_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1188:7 Fxctrl_1__call_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1192:7 Fxctrl_1__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1203:8 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__call_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:1215:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:1222:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

class Fxctrl_1__call_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call_closure? next;
  int get v {
    p('fixture.dart:1233:11 Fxctrl_1__call_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1237:7 Fxctrl_1__call_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1241:8 Fxctrl_1__call_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1245:7 Fxctrl_1__call_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1249:7 Fxctrl_1__call_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1253:7 Fxctrl_1__call_closure.call');
    return a;
  }
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:1259:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1262:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__call_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:1275:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

class Fxctrl_1__generic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_call? next;
  int get v {
    p('fixture.dart:1286:11 Fxctrl_1__generic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1290:7 Fxctrl_1__generic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1294:8 Fxctrl_1__generic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1298:7 Fxctrl_1__generic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1302:7 Fxctrl_1__generic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1306:7 Fxctrl_1__generic_call.call');
    return a;
  }
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:1312:6 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__generic_call() {
  p('fixture.dart:1323:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:1329:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

class Fxctrl_1__generic_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_iface? next;
  int get v {
    p('fixture.dart:1341:11 Fxctrl_1__generic_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1345:7 Fxctrl_1__generic_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1349:8 Fxctrl_1__generic_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1353:7 Fxctrl_1__generic_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1357:7 Fxctrl_1__generic_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1361:7 Fxctrl_1__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1372:8 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__generic_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:1384:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:1390:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxctrl_1__generic_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_closure? next;
  int get v {
    p('fixture.dart:1403:11 Fxctrl_1__generic_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1407:7 Fxctrl_1__generic_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1411:8 Fxctrl_1__generic_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1415:7 Fxctrl_1__generic_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1419:7 Fxctrl_1__generic_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1423:7 Fxctrl_1__generic_closure.call');
    return a;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:1429:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:1435:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1439:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__generic_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

class Fxctrl_1__iface_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_call? next;
  int get v {
    p('fixture.dart:1457:11 Fxctrl_1__iface_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1461:7 Fxctrl_1__iface_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1465:8 Fxctrl_1__iface_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1469:7 Fxctrl_1__iface_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1473:7 Fxctrl_1__iface_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1477:7 Fxctrl_1__iface_call.call');
    return a;
  }
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:1483:6 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__iface_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:1499:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:1506:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

class Fxctrl_1__iface_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_generic? next;
  int get v {
    p('fixture.dart:1518:11 Fxctrl_1__iface_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1522:7 Fxctrl_1__iface_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1526:8 Fxctrl_1__iface_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1530:7 Fxctrl_1__iface_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1534:7 Fxctrl_1__iface_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1538:7 Fxctrl_1__iface_generic.call');
    return a;
  }
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1544:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__iface_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:1561:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1568:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

class Fxctrl_1__iface_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_closure? next;
  int get v {
    p('fixture.dart:1580:11 Fxctrl_1__iface_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1584:7 Fxctrl_1__iface_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1588:8 Fxctrl_1__iface_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1592:7 Fxctrl_1__iface_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1596:7 Fxctrl_1__iface_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1600:7 Fxctrl_1__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:1611:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1614:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final o = Fxctrl_1__iface_closure();
      o.f = b;
      final r = o.addf(a);
      sink(r);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1628:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

class Fxctrl_1__closure_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_call? next;
  int get v {
    p('fixture.dart:1640:11 Fxctrl_1__closure_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1644:7 Fxctrl_1__closure_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1648:8 Fxctrl_1__closure_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1652:7 Fxctrl_1__closure_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1656:7 Fxctrl_1__closure_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1660:7 Fxctrl_1__closure_call.call');
    return a;
  }
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1666:6 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__closure_call();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__closure_call() {
  p('fixture.dart:1677:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1680:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_1__closure_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_generic? next;
  int get v {
    p('fixture.dart:1693:11 Fxctrl_1__closure_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1697:7 Fxctrl_1__closure_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1701:8 Fxctrl_1__closure_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1705:7 Fxctrl_1__closure_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1709:7 Fxctrl_1__closure_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1713:7 Fxctrl_1__closure_generic.call');
    return a;
  }
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1719:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__closure_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1731:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1734:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_1__closure_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_iface? next;
  int get v {
    p('fixture.dart:1747:11 Fxctrl_1__closure_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1751:7 Fxctrl_1__closure_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1755:8 Fxctrl_1__closure_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1759:7 Fxctrl_1__closure_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1763:7 Fxctrl_1__closure_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1767:7 Fxctrl_1__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  void run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1778:8 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1790:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1793:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_1__field_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field_closure? next;
  int get v {
    p('fixture.dart:1807:11 Fxctrl_1__field_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1811:7 Fxctrl_1__field_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1815:8 Fxctrl_1__field_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1819:7 Fxctrl_1__field_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1823:7 Fxctrl_1__field_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1827:7 Fxctrl_1__field_closure.call');
    return a;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;
}

void ctrl_1__field_closure() {
  p('fixture.dart:1837:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1844:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field_closure();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxClIn();
}

class Fxctrl_1__closure_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_field? next;
  int get v {
    p('fixture.dart:1862:11 Fxctrl_1__closure_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1866:7 Fxctrl_1__closure_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1870:8 Fxctrl_1__closure_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1874:7 Fxctrl_1__closure_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1878:7 Fxctrl_1__closure_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1882:7 Fxctrl_1__closure_field.call');
    return a;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:1892:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1895:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__closure_field();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  };
  ctxCl();
}

class Fxctrl_1__field_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field_iface? next;
  int get v {
    p('fixture.dart:1917:11 Fxctrl_1__field_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1921:7 Fxctrl_1__field_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1925:8 Fxctrl_1__field_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1929:7 Fxctrl_1__field_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1933:7 Fxctrl_1__field_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1937:7 Fxctrl_1__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1948:8 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__field_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:1964:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxctrl_1__iface_field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_field? next;
  int get v {
    p('fixture.dart:1980:11 Fxctrl_1__iface_field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1984:7 Fxctrl_1__iface_field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1988:8 Fxctrl_1__iface_field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1992:7 Fxctrl_1__iface_field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1996:7 Fxctrl_1__iface_field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2000:7 Fxctrl_1__iface_field.call');
    return a;
  }
}

class CtxBoxCIfaceFieldIn {
  int f = 0;
}

abstract class CtxRunnerCIfaceField {
  void run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  void run(int ctxArg) {
    p('fixture.dart:2015:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface_field();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:2031:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

class Fxctrl_1__closure_closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure_closure? next;
  int get v {
    p('fixture.dart:2043:11 Fxctrl_1__closure_closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2047:7 Fxctrl_1__closure_closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2051:8 Fxctrl_1__closure_closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2055:7 Fxctrl_1__closure_closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2059:7 Fxctrl_1__closure_closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2063:7 Fxctrl_1__closure_closure.call');
    return a;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:2069:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:2072:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2075:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final o = Fxctrl_1__closure_closure();
      o.f = b;
      final r = o.addf(a);
      sink(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Fxctrl_1__iface_iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface_iface? next;
  int get v {
    p('fixture.dart:2095:11 Fxctrl_1__iface_iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2099:7 Fxctrl_1__iface_iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2103:8 Fxctrl_1__iface_iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2107:7 Fxctrl_1__iface_iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2111:7 Fxctrl_1__iface_iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2115:7 Fxctrl_1__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  void run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:2126:8 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__iface_iface();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:2143:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:2151:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

class Fxctrl_1__generic_generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic_generic? next;
  int get v {
    p('fixture.dart:2163:11 Fxctrl_1__generic_generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:2167:7 Fxctrl_1__generic_generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:2171:8 Fxctrl_1__generic_generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:2175:7 Fxctrl_1__generic_generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:2179:7 Fxctrl_1__generic_generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:2183:7 Fxctrl_1__generic_generic.call');
    return a;
  }
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:2189:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__generic_generic();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:2201:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:2207:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

class Fxflow_method_arg_string__call_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__call_generic? next;
  String get v {
    p('fixture.dart:2219:14 Fxflow_method_arg_string__call_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2223:7 Fxflow_method_arg_string__call_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2227:8 Fxflow_method_arg_string__call_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2231:10 Fxflow_method_arg_string__call_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2235:10 Fxflow_method_arg_string__call_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2239:10 Fxflow_method_arg_string__call_generic.call');
    return a;
  }
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2245:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__call_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:2257:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_method_arg_string__call_generic() {
  p('fixture.dart:2263:6 flow_method_arg_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

class Fxflow_method_arg_string__call_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__call_iface? next;
  String get v {
    p('fixture.dart:2274:14 Fxflow_method_arg_string__call_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2278:7 Fxflow_method_arg_string__call_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2282:8 Fxflow_method_arg_string__call_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2286:10 Fxflow_method_arg_string__call_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2290:10 Fxflow_method_arg_string__call_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2294:10 Fxflow_method_arg_string__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2305:8 CtxImplSECallIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__call_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:2317:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_method_arg_string__call_iface() {
  p('fixture.dart:2324:6 flow_method_arg_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

class Fxflow_method_arg_string__call_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__call_closure? next;
  String get v {
    p('fixture.dart:2335:14 Fxflow_method_arg_string__call_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2339:7 Fxflow_method_arg_string__call_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2343:8 Fxflow_method_arg_string__call_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2347:10 Fxflow_method_arg_string__call_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2351:10 Fxflow_method_arg_string__call_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2355:10 Fxflow_method_arg_string__call_closure.call');
    return a;
  }
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:2361:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2364:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__call_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

void flow_method_arg_string__call_closure() {
  p('fixture.dart:2377:6 flow_method_arg_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

class Fxflow_method_arg_string__generic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__generic_call? next;
  String get v {
    p('fixture.dart:2388:14 Fxflow_method_arg_string__generic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2392:7 Fxflow_method_arg_string__generic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2396:8 Fxflow_method_arg_string__generic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2400:10 Fxflow_method_arg_string__generic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2404:10 Fxflow_method_arg_string__generic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2408:10 Fxflow_method_arg_string__generic_call.call');
    return a;
  }
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:2414:6 ctxCallSEGenericCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__generic_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void flow_method_arg_string__generic_call() {
  p('fixture.dart:2425:6 flow_method_arg_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:2431:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

class Fxflow_method_arg_string__generic_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__generic_iface? next;
  String get v {
    p('fixture.dart:2443:14 Fxflow_method_arg_string__generic_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2447:7 Fxflow_method_arg_string__generic_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2451:8 Fxflow_method_arg_string__generic_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2455:10 Fxflow_method_arg_string__generic_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2459:10 Fxflow_method_arg_string__generic_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2463:10 Fxflow_method_arg_string__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2474:8 CtxImplSEGenericIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__generic_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void flow_method_arg_string__generic_iface() {
  p('fixture.dart:2486:6 flow_method_arg_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:2492:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxflow_method_arg_string__generic_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__generic_closure? next;
  String get v {
    p('fixture.dart:2505:14 Fxflow_method_arg_string__generic_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2509:7 Fxflow_method_arg_string__generic_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2513:8 Fxflow_method_arg_string__generic_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2517:10 Fxflow_method_arg_string__generic_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2521:10 Fxflow_method_arg_string__generic_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2525:10 Fxflow_method_arg_string__generic_closure.call');
    return a;
  }
}

void flow_method_arg_string__generic_closure() {
  p('fixture.dart:2531:6 flow_method_arg_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:2537:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2541:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__generic_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

class Fxflow_method_arg_string__iface_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface_call? next;
  String get v {
    p('fixture.dart:2559:14 Fxflow_method_arg_string__iface_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2563:7 Fxflow_method_arg_string__iface_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2567:8 Fxflow_method_arg_string__iface_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2571:10 Fxflow_method_arg_string__iface_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2575:10 Fxflow_method_arg_string__iface_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2579:10 Fxflow_method_arg_string__iface_call.call');
    return a;
  }
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:2585:6 ctxCallSEIfaceCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__iface_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:2601:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_method_arg_string__iface_call() {
  p('fixture.dart:2608:6 flow_method_arg_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__iface_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface_generic? next;
  String get v {
    p('fixture.dart:2620:14 Fxflow_method_arg_string__iface_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2624:7 Fxflow_method_arg_string__iface_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2628:8 Fxflow_method_arg_string__iface_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2632:10 Fxflow_method_arg_string__iface_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2636:10 Fxflow_method_arg_string__iface_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2640:10 Fxflow_method_arg_string__iface_generic.call');
    return a;
  }
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2646:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__iface_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:2663:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_method_arg_string__iface_generic() {
  p('fixture.dart:2670:6 flow_method_arg_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__iface_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface_closure? next;
  String get v {
    p('fixture.dart:2682:14 Fxflow_method_arg_string__iface_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2686:7 Fxflow_method_arg_string__iface_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2690:8 Fxflow_method_arg_string__iface_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2694:10 Fxflow_method_arg_string__iface_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2698:10 Fxflow_method_arg_string__iface_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2702:10 Fxflow_method_arg_string__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:2713:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2716:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final o = Fxflow_method_arg_string__iface_closure();
      o.f = b;
      final r = o.addf(a);
      sinkString(r);
    };
    ctxClIn();
  }
}

void flow_method_arg_string__iface_closure() {
  p('fixture.dart:2730:6 flow_method_arg_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__closure_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure_call? next;
  String get v {
    p('fixture.dart:2742:14 Fxflow_method_arg_string__closure_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2746:7 Fxflow_method_arg_string__closure_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2750:8 Fxflow_method_arg_string__closure_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2754:10 Fxflow_method_arg_string__closure_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2758:10 Fxflow_method_arg_string__closure_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2762:10 Fxflow_method_arg_string__closure_call.call');
    return a;
  }
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:2768:6 ctxCallSEClosureCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__closure_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void flow_method_arg_string__closure_call() {
  p('fixture.dart:2779:6 flow_method_arg_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2782:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg_string__closure_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure_generic? next;
  String get v {
    p('fixture.dart:2795:14 Fxflow_method_arg_string__closure_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2799:7 Fxflow_method_arg_string__closure_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2803:8 Fxflow_method_arg_string__closure_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2807:10 Fxflow_method_arg_string__closure_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2811:10 Fxflow_method_arg_string__closure_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2815:10 Fxflow_method_arg_string__closure_generic.call');
    return a;
  }
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2821:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__closure_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void flow_method_arg_string__closure_generic() {
  p('fixture.dart:2833:6 flow_method_arg_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2836:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg_string__closure_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure_iface? next;
  String get v {
    p('fixture.dart:2849:14 Fxflow_method_arg_string__closure_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2853:7 Fxflow_method_arg_string__closure_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2857:8 Fxflow_method_arg_string__closure_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2861:10 Fxflow_method_arg_string__closure_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2865:10 Fxflow_method_arg_string__closure_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2869:10 Fxflow_method_arg_string__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerSEClosureIfaceIn {
  void run(String src);
}

class CtxImplSEClosureIfaceIn implements CtxRunnerSEClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2880:8 CtxImplSEClosureIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__closure_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void flow_method_arg_string__closure_iface() {
  p('fixture.dart:2892:6 flow_method_arg_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2895:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Fxflow_method_arg_string__field_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__field_closure? next;
  String get v {
    p('fixture.dart:2909:14 Fxflow_method_arg_string__field_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2913:7 Fxflow_method_arg_string__field_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2917:8 Fxflow_method_arg_string__field_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2921:10 Fxflow_method_arg_string__field_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2925:10 Fxflow_method_arg_string__field_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2929:10 Fxflow_method_arg_string__field_closure.call');
    return a;
  }
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_method_arg_string__field_closure() {
  p('fixture.dart:2939:6 flow_method_arg_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2946:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__field_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

class Fxflow_method_arg_string__closure_field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure_field? next;
  String get v {
    p('fixture.dart:2964:14 Fxflow_method_arg_string__closure_field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:2968:7 Fxflow_method_arg_string__closure_field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:2972:8 Fxflow_method_arg_string__closure_field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:2976:10 Fxflow_method_arg_string__closure_field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:2980:10 Fxflow_method_arg_string__closure_field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:2984:10 Fxflow_method_arg_string__closure_field.call');
    return a;
  }
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_method_arg_string__closure_field() {
  p('fixture.dart:2994:6 flow_method_arg_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2997:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__closure_field();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_method_arg_string__field_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__field_iface? next;
  String get v {
    p('fixture.dart:3019:14 Fxflow_method_arg_string__field_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3023:7 Fxflow_method_arg_string__field_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3027:8 Fxflow_method_arg_string__field_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3031:10 Fxflow_method_arg_string__field_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3035:10 Fxflow_method_arg_string__field_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3039:10 Fxflow_method_arg_string__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:3050:8 CtxImplSEFieldIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__field_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_method_arg_string__field_iface() {
  p('fixture.dart:3066:6 flow_method_arg_string__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSEFieldIfaceIn ctxRIn = CtxImplSEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxflow_method_arg_string__iface_field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface_field? next;
  String get v {
    p('fixture.dart:3082:14 Fxflow_method_arg_string__iface_field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3086:7 Fxflow_method_arg_string__iface_field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3090:8 Fxflow_method_arg_string__iface_field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3094:10 Fxflow_method_arg_string__iface_field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3098:10 Fxflow_method_arg_string__iface_field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3102:10 Fxflow_method_arg_string__iface_field.call');
    return a;
  }
}

class CtxBoxSEIfaceFieldIn {
  String f = "";
}

abstract class CtxRunnerSEIfaceField {
  void run(String src);
}

class CtxImplSEIfaceField implements CtxRunnerSEIfaceField {
  void run(String ctxArg) {
    p('fixture.dart:3117:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__iface_field();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void flow_method_arg_string__iface_field() {
  p('fixture.dart:3133:6 flow_method_arg_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__closure_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__closure_closure? next;
  String get v {
    p('fixture.dart:3145:14 Fxflow_method_arg_string__closure_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3149:7 Fxflow_method_arg_string__closure_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3153:8 Fxflow_method_arg_string__closure_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3157:10 Fxflow_method_arg_string__closure_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3161:10 Fxflow_method_arg_string__closure_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3165:10 Fxflow_method_arg_string__closure_closure.call');
    return a;
  }
}

void flow_method_arg_string__closure_closure() {
  p('fixture.dart:3171:6 flow_method_arg_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:3174:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:3177:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final o = Fxflow_method_arg_string__closure_closure();
      o.f = b;
      final r = o.addf(a);
      sinkString(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Fxflow_method_arg_string__iface_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__iface_iface? next;
  String get v {
    p('fixture.dart:3197:14 Fxflow_method_arg_string__iface_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3201:7 Fxflow_method_arg_string__iface_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3205:8 Fxflow_method_arg_string__iface_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3209:10 Fxflow_method_arg_string__iface_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3213:10 Fxflow_method_arg_string__iface_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3217:10 Fxflow_method_arg_string__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerSEIfaceIfaceIn {
  void run(String src);
}

class CtxImplSEIfaceIfaceIn implements CtxRunnerSEIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:3228:8 CtxImplSEIfaceIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__iface_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:3245:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_method_arg_string__iface_iface() {
  p('fixture.dart:3253:6 flow_method_arg_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

class Fxflow_method_arg_string__generic_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__generic_generic? next;
  String get v {
    p('fixture.dart:3265:14 Fxflow_method_arg_string__generic_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3269:7 Fxflow_method_arg_string__generic_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3273:8 Fxflow_method_arg_string__generic_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3277:10 Fxflow_method_arg_string__generic_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3281:10 Fxflow_method_arg_string__generic_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3285:10 Fxflow_method_arg_string__generic_generic.call');
    return a;
  }
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:3291:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__generic_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void flow_method_arg_string__generic_generic() {
  p('fixture.dart:3303:6 flow_method_arg_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:3309:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

class Fxctrl_2__call_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call_generic? next;
  String get v {
    p('fixture.dart:3321:14 Fxctrl_2__call_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3325:7 Fxctrl_2__call_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3329:8 Fxctrl_2__call_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3333:10 Fxctrl_2__call_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3337:10 Fxctrl_2__call_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3341:10 Fxctrl_2__call_generic.call');
    return a;
  }
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:3347:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__call_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:3359:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:3365:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

class Fxctrl_2__call_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call_iface? next;
  String get v {
    p('fixture.dart:3376:14 Fxctrl_2__call_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3380:7 Fxctrl_2__call_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3384:8 Fxctrl_2__call_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3388:10 Fxctrl_2__call_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3392:10 Fxctrl_2__call_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3396:10 Fxctrl_2__call_iface.call');
    return a;
  }
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:3407:8 CtxImplSCCallIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__call_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:3419:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:3426:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

class Fxctrl_2__call_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call_closure? next;
  String get v {
    p('fixture.dart:3437:14 Fxctrl_2__call_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3441:7 Fxctrl_2__call_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3445:8 Fxctrl_2__call_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3449:10 Fxctrl_2__call_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3453:10 Fxctrl_2__call_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3457:10 Fxctrl_2__call_closure.call');
    return a;
  }
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:3463:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:3466:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__call_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:3479:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

class Fxctrl_2__generic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic_call? next;
  String get v {
    p('fixture.dart:3490:14 Fxctrl_2__generic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3494:7 Fxctrl_2__generic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3498:8 Fxctrl_2__generic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3502:10 Fxctrl_2__generic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3506:10 Fxctrl_2__generic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3510:10 Fxctrl_2__generic_call.call');
    return a;
  }
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:3516:6 ctxCallSCGenericCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__generic_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctrl_2__generic_call() {
  p('fixture.dart:3527:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:3533:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

class Fxctrl_2__generic_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic_iface? next;
  String get v {
    p('fixture.dart:3545:14 Fxctrl_2__generic_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3549:7 Fxctrl_2__generic_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3553:8 Fxctrl_2__generic_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3557:10 Fxctrl_2__generic_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3561:10 Fxctrl_2__generic_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3565:10 Fxctrl_2__generic_iface.call');
    return a;
  }
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:3576:8 CtxImplSCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__generic_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:3588:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:3594:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxctrl_2__generic_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic_closure? next;
  String get v {
    p('fixture.dart:3607:14 Fxctrl_2__generic_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3611:7 Fxctrl_2__generic_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3615:8 Fxctrl_2__generic_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3619:10 Fxctrl_2__generic_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3623:10 Fxctrl_2__generic_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3627:10 Fxctrl_2__generic_closure.call');
    return a;
  }
}

void ctrl_2__generic_closure() {
  p('fixture.dart:3633:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:3639:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:3643:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__generic_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

class Fxctrl_2__iface_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface_call? next;
  String get v {
    p('fixture.dart:3661:14 Fxctrl_2__iface_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3665:7 Fxctrl_2__iface_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3669:8 Fxctrl_2__iface_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3673:10 Fxctrl_2__iface_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3677:10 Fxctrl_2__iface_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3681:10 Fxctrl_2__iface_call.call');
    return a;
  }
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:3687:6 ctxCallSCIfaceCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__iface_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:3703:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:3710:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

class Fxctrl_2__iface_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface_generic? next;
  String get v {
    p('fixture.dart:3722:14 Fxctrl_2__iface_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3726:7 Fxctrl_2__iface_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3730:8 Fxctrl_2__iface_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3734:10 Fxctrl_2__iface_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3738:10 Fxctrl_2__iface_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3742:10 Fxctrl_2__iface_generic.call');
    return a;
  }
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:3748:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__iface_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:3765:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:3772:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

class Fxctrl_2__iface_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface_closure? next;
  String get v {
    p('fixture.dart:3784:14 Fxctrl_2__iface_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3788:7 Fxctrl_2__iface_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3792:8 Fxctrl_2__iface_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3796:10 Fxctrl_2__iface_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3800:10 Fxctrl_2__iface_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3804:10 Fxctrl_2__iface_closure.call');
    return a;
  }
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:3815:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:3818:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final o = Fxctrl_2__iface_closure();
      o.f = b;
      final r = o.addf(a);
      sinkString(r);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:3832:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

class Fxctrl_2__closure_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure_call? next;
  String get v {
    p('fixture.dart:3844:14 Fxctrl_2__closure_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3848:7 Fxctrl_2__closure_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3852:8 Fxctrl_2__closure_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3856:10 Fxctrl_2__closure_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3860:10 Fxctrl_2__closure_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3864:10 Fxctrl_2__closure_call.call');
    return a;
  }
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:3870:6 ctxCallSCClosureCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__closure_call();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctrl_2__closure_call() {
  p('fixture.dart:3881:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:3884:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_2__closure_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure_generic? next;
  String get v {
    p('fixture.dart:3897:14 Fxctrl_2__closure_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3901:7 Fxctrl_2__closure_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3905:8 Fxctrl_2__closure_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3909:10 Fxctrl_2__closure_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3913:10 Fxctrl_2__closure_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3917:10 Fxctrl_2__closure_generic.call');
    return a;
  }
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:3923:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__closure_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:3935:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:3938:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_2__closure_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure_iface? next;
  String get v {
    p('fixture.dart:3951:14 Fxctrl_2__closure_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:3955:7 Fxctrl_2__closure_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:3959:8 Fxctrl_2__closure_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:3963:10 Fxctrl_2__closure_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:3967:10 Fxctrl_2__closure_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:3971:10 Fxctrl_2__closure_iface.call');
    return a;
  }
}

abstract class CtxRunnerSCClosureIfaceIn {
  void run(String src);
}

class CtxImplSCClosureIfaceIn implements CtxRunnerSCClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:3982:8 CtxImplSCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__closure_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:3994:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:3997:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSCClosureIfaceIn ctxRIn = CtxImplSCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Fxctrl_2__field_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__field_closure? next;
  String get v {
    p('fixture.dart:4011:14 Fxctrl_2__field_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4015:7 Fxctrl_2__field_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4019:8 Fxctrl_2__field_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4023:10 Fxctrl_2__field_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4027:10 Fxctrl_2__field_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4031:10 Fxctrl_2__field_closure.call');
    return a;
  }
}

class CtxBoxSCFieldClosure {
  String f = "";
}

void ctrl_2__field_closure() {
  p('fixture.dart:4041:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:4048:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__field_closure();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxClIn();
}

class Fxctrl_2__closure_field {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure_field? next;
  String get v {
    p('fixture.dart:4066:14 Fxctrl_2__closure_field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4070:7 Fxctrl_2__closure_field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4074:8 Fxctrl_2__closure_field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4078:10 Fxctrl_2__closure_field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4082:10 Fxctrl_2__closure_field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4086:10 Fxctrl_2__closure_field.call');
    return a;
  }
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:4096:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:4099:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__closure_field();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxctrl_2__field_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__field_iface? next;
  String get v {
    p('fixture.dart:4121:14 Fxctrl_2__field_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4125:7 Fxctrl_2__field_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4129:8 Fxctrl_2__field_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4133:10 Fxctrl_2__field_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4137:10 Fxctrl_2__field_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4141:10 Fxctrl_2__field_iface.call');
    return a;
  }
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:4152:8 CtxImplSCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__field_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:4168:6 ctrl_2__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSCFieldIfaceIn ctxRIn = CtxImplSCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Fxctrl_2__iface_field {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface_field? next;
  String get v {
    p('fixture.dart:4184:14 Fxctrl_2__iface_field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4188:7 Fxctrl_2__iface_field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4192:8 Fxctrl_2__iface_field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4196:10 Fxctrl_2__iface_field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4200:10 Fxctrl_2__iface_field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4204:10 Fxctrl_2__iface_field.call');
    return a;
  }
}

class CtxBoxSCIfaceFieldIn {
  String f = "";
}

abstract class CtxRunnerSCIfaceField {
  void run(String src);
}

class CtxImplSCIfaceField implements CtxRunnerSCIfaceField {
  void run(String ctxArg) {
    p('fixture.dart:4219:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__iface_field();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:4235:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

class Fxctrl_2__closure_closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure_closure? next;
  String get v {
    p('fixture.dart:4247:14 Fxctrl_2__closure_closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4251:7 Fxctrl_2__closure_closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4255:8 Fxctrl_2__closure_closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4259:10 Fxctrl_2__closure_closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4263:10 Fxctrl_2__closure_closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4267:10 Fxctrl_2__closure_closure.call');
    return a;
  }
}

void ctrl_2__closure_closure() {
  p('fixture.dart:4273:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:4276:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:4279:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final o = Fxctrl_2__closure_closure();
      o.f = b;
      final r = o.addf(a);
      sinkString(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Fxctrl_2__iface_iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface_iface? next;
  String get v {
    p('fixture.dart:4299:14 Fxctrl_2__iface_iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4303:7 Fxctrl_2__iface_iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4307:8 Fxctrl_2__iface_iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4311:10 Fxctrl_2__iface_iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4315:10 Fxctrl_2__iface_iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4319:10 Fxctrl_2__iface_iface.call');
    return a;
  }
}

abstract class CtxRunnerSCIfaceIfaceIn {
  void run(String src);
}

class CtxImplSCIfaceIfaceIn implements CtxRunnerSCIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:4330:8 CtxImplSCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__iface_iface();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:4347:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:4355:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

class Fxctrl_2__generic_generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic_generic? next;
  String get v {
    p('fixture.dart:4367:14 Fxctrl_2__generic_generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:4371:7 Fxctrl_2__generic_generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:4375:8 Fxctrl_2__generic_generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:4379:10 Fxctrl_2__generic_generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:4383:10 Fxctrl_2__generic_generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:4387:10 Fxctrl_2__generic_generic.call');
    return a;
  }
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:4393:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__generic_generic();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:4405:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:4411:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__call_generic': flow_method_arg__call_generic, 'flow_method_arg__call_iface': flow_method_arg__call_iface, 'flow_method_arg__call_closure': flow_method_arg__call_closure, 'flow_method_arg__generic_call': flow_method_arg__generic_call, 'flow_method_arg__generic_iface': flow_method_arg__generic_iface, 'flow_method_arg__generic_closure': flow_method_arg__generic_closure, 'flow_method_arg__iface_call': flow_method_arg__iface_call, 'flow_method_arg__iface_generic': flow_method_arg__iface_generic, 'flow_method_arg__iface_closure': flow_method_arg__iface_closure, 'flow_method_arg__closure_call': flow_method_arg__closure_call, 'flow_method_arg__closure_generic': flow_method_arg__closure_generic, 'flow_method_arg__closure_iface': flow_method_arg__closure_iface, 'flow_method_arg__field_closure': flow_method_arg__field_closure, 'flow_method_arg__closure_field': flow_method_arg__closure_field, 'flow_method_arg__field_iface': flow_method_arg__field_iface, 'flow_method_arg__iface_field': flow_method_arg__iface_field, 'flow_method_arg__closure_closure': flow_method_arg__closure_closure, 'flow_method_arg__iface_iface': flow_method_arg__iface_iface, 'flow_method_arg__generic_generic': flow_method_arg__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_method_arg_string__call_generic': flow_method_arg_string__call_generic, 'flow_method_arg_string__call_iface': flow_method_arg_string__call_iface, 'flow_method_arg_string__call_closure': flow_method_arg_string__call_closure, 'flow_method_arg_string__generic_call': flow_method_arg_string__generic_call, 'flow_method_arg_string__generic_iface': flow_method_arg_string__generic_iface, 'flow_method_arg_string__generic_closure': flow_method_arg_string__generic_closure, 'flow_method_arg_string__iface_call': flow_method_arg_string__iface_call, 'flow_method_arg_string__iface_generic': flow_method_arg_string__iface_generic, 'flow_method_arg_string__iface_closure': flow_method_arg_string__iface_closure, 'flow_method_arg_string__closure_call': flow_method_arg_string__closure_call, 'flow_method_arg_string__closure_generic': flow_method_arg_string__closure_generic, 'flow_method_arg_string__closure_iface': flow_method_arg_string__closure_iface, 'flow_method_arg_string__field_closure': flow_method_arg_string__field_closure, 'flow_method_arg_string__closure_field': flow_method_arg_string__closure_field, 'flow_method_arg_string__field_iface': flow_method_arg_string__field_iface, 'flow_method_arg_string__iface_field': flow_method_arg_string__iface_field, 'flow_method_arg_string__closure_closure': flow_method_arg_string__closure_closure, 'flow_method_arg_string__iface_iface': flow_method_arg_string__iface_iface, 'flow_method_arg_string__generic_generic': flow_method_arg_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
