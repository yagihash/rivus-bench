import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__call_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:12:16 Ixflow_store_load__call_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:16:17 Ixflow_store_load__call_generic.[]=');
    _v = x;
  }
}

int ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:22:5 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:33:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_store_load__call_generic() {
  p('fixture.dart:40:6 flow_store_load__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__call_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:49:16 Ixflow_store_load__call_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:53:17 Ixflow_store_load__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:64:7 CtxImplECallIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__call_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:75:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_store_load__call_iface() {
  p('fixture.dart:83:6 flow_store_load__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__call_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:92:16 Ixflow_store_load__call_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:96:17 Ixflow_store_load__call_closure.[]=');
    _v = x;
  }
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:102:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:105:19 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__call_closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_store_load__call_closure() {
  p('fixture.dart:118:6 flow_store_load__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__generic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:127:16 Ixflow_store_load__generic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:131:17 Ixflow_store_load__generic_call.[]=');
    _v = x;
  }
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:137:5 ctxCallEGenericCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic_call();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__generic_call() {
  p('fixture.dart:147:6 flow_store_load__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:154:5 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallEGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Ixflow_store_load__generic_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:164:16 Ixflow_store_load__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:168:17 Ixflow_store_load__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  int run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:179:7 CtxImplEGenericIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__generic_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void flow_store_load__generic_iface() {
  p('fixture.dart:190:6 flow_store_load__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:197:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Ixflow_store_load__generic_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:208:16 Ixflow_store_load__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:212:17 Ixflow_store_load__generic_closure.[]=');
    _v = x;
  }
}

void flow_store_load__generic_closure() {
  p('fixture.dart:218:6 flow_store_load__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:225:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:229:19 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__generic_closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Ixflow_store_load__iface_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:244:16 Ixflow_store_load__iface_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:248:17 Ixflow_store_load__iface_call.[]=');
    _v = x;
  }
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:254:5 ctxCallEIfaceCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__iface_call();
  b[0] = a;
  final r = b[1];
  return r;
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:269:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_store_load__iface_call() {
  p('fixture.dart:277:6 flow_store_load__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__iface_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:287:16 Ixflow_store_load__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:291:17 Ixflow_store_load__iface_generic.[]=');
    _v = x;
  }
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:297:5 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__iface_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:313:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_store_load__iface_generic() {
  p('fixture.dart:321:6 flow_store_load__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__iface_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:331:16 Ixflow_store_load__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:335:17 Ixflow_store_load__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEIfaceClosure {
  int run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:346:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:349:21 func-lit');
      final a = ctxSrc;
      final u = 20;
      final b = Ixflow_store_load__iface_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_store_load__iface_closure() {
  p('fixture.dart:363:6 flow_store_load__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__closure_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:373:16 Ixflow_store_load__closure_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:377:17 Ixflow_store_load__closure_call.[]=');
    _v = x;
  }
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:383:5 ctxCallEClosureCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__closure_call();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__closure_call() {
  p('fixture.dart:393:6 flow_store_load__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:396:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__closure_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:408:16 Ixflow_store_load__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:412:17 Ixflow_store_load__closure_generic.[]=');
    _v = x;
  }
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:418:5 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__closure_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__closure_generic() {
  p('fixture.dart:429:6 flow_store_load__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:432:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__closure_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:444:16 Ixflow_store_load__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:448:17 Ixflow_store_load__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  int run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:459:7 CtxImplEClosureIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void flow_store_load__closure_iface() {
  p('fixture.dart:470:6 flow_store_load__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:473:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__field_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:486:16 Ixflow_store_load__field_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:490:17 Ixflow_store_load__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:499:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:502:21 func-lit');
      final a = ctxSrc;
      final u = 20;
      final b = Ixflow_store_load__field_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_store_load__field_closure() {
  p('fixture.dart:516:6 flow_store_load__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixflow_store_load__closure_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:527:16 Ixflow_store_load__closure_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:531:17 Ixflow_store_load__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:540:8 CtxBoxEClosureFieldIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure_field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

void flow_store_load__closure_field() {
  p('fixture.dart:551:6 flow_store_load__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:554:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__field_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:568:16 Ixflow_store_load__field_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:572:17 Ixflow_store_load__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  int run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:583:7 CtxImplEFieldIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__field_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:597:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_store_load__field_iface() {
  p('fixture.dart:606:6 flow_store_load__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixflow_store_load__iface_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:617:16 Ixflow_store_load__iface_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:621:17 Ixflow_store_load__iface_field.[]=');
    _v = x;
  }
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:630:8 CtxBoxEIfaceFieldIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface_field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:646:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_store_load__iface_field() {
  p('fixture.dart:656:6 flow_store_load__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__closure_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:666:16 Ixflow_store_load__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:670:17 Ixflow_store_load__closure_closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure_closure() {
  p('fixture.dart:676:6 flow_store_load__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:679:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:682:21 func-lit');
      final a = ctxSrc;
      final u = 20;
      final b = Ixflow_store_load__closure_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixflow_store_load__iface_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:700:16 Ixflow_store_load__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:704:17 Ixflow_store_load__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  int run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:715:7 CtxImplEIfaceIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:731:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_store_load__iface_iface() {
  p('fixture.dart:740:6 flow_store_load__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixflow_store_load__generic_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:750:16 Ixflow_store_load__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:754:17 Ixflow_store_load__generic_generic.[]=');
    _v = x;
  }
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:760:5 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

void flow_store_load__generic_generic() {
  p('fixture.dart:771:6 flow_store_load__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:778:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

class Ixctrl_1__call_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:788:16 Ixctrl_1__call_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:792:17 Ixctrl_1__call_generic.[]=');
    _v = x;
  }
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:798:5 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:809:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:816:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

class Ixctrl_1__call_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:825:16 Ixctrl_1__call_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:829:17 Ixctrl_1__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:840:7 CtxImplCCallIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__call_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:851:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:859:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

class Ixctrl_1__call_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:868:16 Ixctrl_1__call_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:872:17 Ixctrl_1__call_closure.[]=');
    _v = x;
  }
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:878:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:881:19 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__call_closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:894:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

class Ixctrl_1__generic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:903:16 Ixctrl_1__generic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:907:17 Ixctrl_1__generic_call.[]=');
    _v = x;
  }
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:913:5 ctxCallCGenericCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__generic_call();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__generic_call() {
  p('fixture.dart:923:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:930:5 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallCGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Ixctrl_1__generic_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:940:16 Ixctrl_1__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:944:17 Ixctrl_1__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  int run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:955:7 CtxImplCGenericIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__generic_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:966:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:973:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Ixctrl_1__generic_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:984:16 Ixctrl_1__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:988:17 Ixctrl_1__generic_closure.[]=');
    _v = x;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:994:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:1001:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1005:19 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__generic_closure();
    b[0] = a;
    final r = b[1];
    return r;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Ixctrl_1__iface_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1020:16 Ixctrl_1__iface_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1024:17 Ixctrl_1__iface_call.[]=');
    _v = x;
  }
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:1030:5 ctxCallCIfaceCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__iface_call();
  b[0] = a;
  final r = b[1];
  return r;
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:1045:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:1053:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__iface_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1063:16 Ixctrl_1__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1067:17 Ixctrl_1__iface_generic.[]=');
    _v = x;
  }
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1073:5 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__iface_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:1089:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1097:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__iface_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1107:16 Ixctrl_1__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1111:17 Ixctrl_1__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCIfaceClosure {
  int run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:1122:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1125:21 func-lit');
      final a = 10;
      final u = ctxSrc;
      final b = Ixctrl_1__iface_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1139:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__closure_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1149:16 Ixctrl_1__closure_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1153:17 Ixctrl_1__closure_call.[]=');
    _v = x;
  }
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1159:5 ctxCallCClosureCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__closure_call();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__closure_call() {
  p('fixture.dart:1169:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1172:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__closure_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1184:16 Ixctrl_1__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1188:17 Ixctrl_1__closure_generic.[]=');
    _v = x;
  }
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1194:5 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__closure_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1205:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1208:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__closure_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1220:16 Ixctrl_1__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1224:17 Ixctrl_1__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  int run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1235:7 CtxImplCClosureIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1246:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1249:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__field_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1262:16 Ixctrl_1__field_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1266:17 Ixctrl_1__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1275:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1278:21 func-lit');
      final a = 10;
      final u = ctxSrc;
      final b = Ixctrl_1__field_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:1292:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixctrl_1__closure_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1303:16 Ixctrl_1__closure_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1307:17 Ixctrl_1__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1316:8 CtxBoxCClosureFieldIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure_field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:1327:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1330:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__field_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1344:16 Ixctrl_1__field_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1348:17 Ixctrl_1__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  int run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1359:7 CtxImplCFieldIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__field_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1373:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:1382:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ixctrl_1__iface_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1393:16 Ixctrl_1__iface_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1397:17 Ixctrl_1__iface_field.[]=');
    _v = x;
  }
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1406:8 CtxBoxCIfaceFieldIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface_field();
    b[0] = a;
    final r = b[1];
    this.f = r;
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:1422:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1432:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__closure_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1442:16 Ixctrl_1__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1446:17 Ixctrl_1__closure_closure.[]=');
    _v = x;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1452:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1455:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1458:21 func-lit');
      final a = 10;
      final u = ctxSrc;
      final b = Ixctrl_1__closure_closure();
      b[0] = a;
      final r = b[1];
      return r;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ixctrl_1__iface_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1476:16 Ixctrl_1__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1480:17 Ixctrl_1__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  int run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1491:7 CtxImplCIfaceIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface_iface();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1507:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1516:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ixctrl_1__generic_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1526:16 Ixctrl_1__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1530:17 Ixctrl_1__generic_generic.[]=');
    _v = x;
  }
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1536:5 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__generic_generic();
  b[0] = a;
  final r = b[1];
  return r;
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1547:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1554:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call_generic': flow_store_load__call_generic, 'flow_store_load__call_iface': flow_store_load__call_iface, 'flow_store_load__call_closure': flow_store_load__call_closure, 'flow_store_load__generic_call': flow_store_load__generic_call, 'flow_store_load__generic_iface': flow_store_load__generic_iface, 'flow_store_load__generic_closure': flow_store_load__generic_closure, 'flow_store_load__iface_call': flow_store_load__iface_call, 'flow_store_load__iface_generic': flow_store_load__iface_generic, 'flow_store_load__iface_closure': flow_store_load__iface_closure, 'flow_store_load__closure_call': flow_store_load__closure_call, 'flow_store_load__closure_generic': flow_store_load__closure_generic, 'flow_store_load__closure_iface': flow_store_load__closure_iface, 'flow_store_load__field_closure': flow_store_load__field_closure, 'flow_store_load__closure_field': flow_store_load__closure_field, 'flow_store_load__field_iface': flow_store_load__field_iface, 'flow_store_load__iface_field': flow_store_load__iface_field, 'flow_store_load__closure_closure': flow_store_load__closure_closure, 'flow_store_load__iface_iface': flow_store_load__iface_iface, 'flow_store_load__generic_generic': flow_store_load__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
