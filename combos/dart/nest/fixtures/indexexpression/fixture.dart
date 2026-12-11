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

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:22:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:33:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_store_load__call_generic() {
  p('fixture.dart:39:6 flow_store_load__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

class Ixflow_store_load__call_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:47:16 Ixflow_store_load__call_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:51:17 Ixflow_store_load__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:62:8 CtxImplECallIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__call_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:73:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_store_load__call_iface() {
  p('fixture.dart:80:6 flow_store_load__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

class Ixflow_store_load__call_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:88:16 Ixflow_store_load__call_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:92:17 Ixflow_store_load__call_closure.[]=');
    _v = x;
  }
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:98:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:101:19 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__call_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

void flow_store_load__call_closure() {
  p('fixture.dart:113:6 flow_store_load__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

class Ixflow_store_load__generic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:121:16 Ixflow_store_load__generic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:125:17 Ixflow_store_load__generic_call.[]=');
    _v = x;
  }
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:131:6 ctxCallEGenericCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__generic_call() {
  p('fixture.dart:141:6 flow_store_load__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:147:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

class Ixflow_store_load__generic_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:156:16 Ixflow_store_load__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:160:17 Ixflow_store_load__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:171:8 CtxImplEGenericIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__generic_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__generic_iface() {
  p('fixture.dart:182:6 flow_store_load__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:188:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixflow_store_load__generic_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:198:16 Ixflow_store_load__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:202:17 Ixflow_store_load__generic_closure.[]=');
    _v = x;
  }
}

void flow_store_load__generic_closure() {
  p('fixture.dart:208:6 flow_store_load__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:214:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:218:19 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__generic_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

class Ixflow_store_load__iface_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:232:16 Ixflow_store_load__iface_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:236:17 Ixflow_store_load__iface_call.[]=');
    _v = x;
  }
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:242:6 ctxCallEIfaceCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__iface_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:257:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_store_load__iface_call() {
  p('fixture.dart:264:6 flow_store_load__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

class Ixflow_store_load__iface_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:273:16 Ixflow_store_load__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:277:17 Ixflow_store_load__iface_generic.[]=');
    _v = x;
  }
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:283:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__iface_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:299:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_store_load__iface_generic() {
  p('fixture.dart:306:6 flow_store_load__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

class Ixflow_store_load__iface_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:315:16 Ixflow_store_load__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:319:17 Ixflow_store_load__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:330:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:333:21 func-lit');
      final a = ctxSrc;
      final u = 20;
      final b = Ixflow_store_load__iface_closure();
      b[0] = a;
      final r = b[1];
      sink(r);
    };
    ctxClIn();
  }
}

void flow_store_load__iface_closure() {
  p('fixture.dart:346:6 flow_store_load__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

class Ixflow_store_load__closure_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:355:16 Ixflow_store_load__closure_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:359:17 Ixflow_store_load__closure_call.[]=');
    _v = x;
  }
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:365:6 ctxCallEClosureCallIn');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__closure_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__closure_call() {
  p('fixture.dart:375:6 flow_store_load__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:378:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load__closure_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:388:16 Ixflow_store_load__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:392:17 Ixflow_store_load__closure_generic.[]=');
    _v = x;
  }
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:398:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__closure_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__closure_generic() {
  p('fixture.dart:409:6 flow_store_load__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:412:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load__closure_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:422:16 Ixflow_store_load__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:426:17 Ixflow_store_load__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  void run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:437:8 CtxImplEClosureIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__closure_iface() {
  p('fixture.dart:448:6 flow_store_load__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:451:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load__field_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:462:16 Ixflow_store_load__field_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:466:17 Ixflow_store_load__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_store_load__field_closure() {
  p('fixture.dart:476:6 flow_store_load__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:483:19 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__field_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

class Ixflow_store_load__closure_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:497:16 Ixflow_store_load__closure_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:501:17 Ixflow_store_load__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_store_load__closure_field() {
  p('fixture.dart:511:6 flow_store_load__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:514:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure_field();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixflow_store_load__field_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:532:16 Ixflow_store_load__field_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:536:17 Ixflow_store_load__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:547:8 CtxImplEFieldIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__field_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_store_load__field_iface() {
  p('fixture.dart:562:6 flow_store_load__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixflow_store_load__iface_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:575:16 Ixflow_store_load__iface_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:579:17 Ixflow_store_load__iface_field.[]=');
    _v = x;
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
    p('fixture.dart:594:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface_field();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__iface_field() {
  p('fixture.dart:609:6 flow_store_load__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

class Ixflow_store_load__closure_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:618:16 Ixflow_store_load__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:622:17 Ixflow_store_load__closure_closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure_closure() {
  p('fixture.dart:628:6 flow_store_load__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:631:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:634:21 func-lit');
      final a = ctxSrc;
      final u = 20;
      final b = Ixflow_store_load__closure_closure();
      b[0] = a;
      final r = b[1];
      sink(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Ixflow_store_load__iface_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:650:16 Ixflow_store_load__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:654:17 Ixflow_store_load__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  void run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:665:8 CtxImplEIfaceIfaceIn.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__iface_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:681:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_store_load__iface_iface() {
  p('fixture.dart:689:6 flow_store_load__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

class Ixflow_store_load__generic_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:698:16 Ixflow_store_load__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:702:17 Ixflow_store_load__generic_generic.[]=');
    _v = x;
  }
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:708:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__generic_generic() {
  p('fixture.dart:719:6 flow_store_load__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:725:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

class Ixctrl_1__call_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:734:16 Ixctrl_1__call_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:738:17 Ixctrl_1__call_generic.[]=');
    _v = x;
  }
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:744:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:755:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:761:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

class Ixctrl_1__call_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:769:16 Ixctrl_1__call_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:773:17 Ixctrl_1__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:784:8 CtxImplCCallIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__call_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:795:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:802:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

class Ixctrl_1__call_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:810:16 Ixctrl_1__call_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:814:17 Ixctrl_1__call_closure.[]=');
    _v = x;
  }
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:820:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:823:19 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__call_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:835:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

class Ixctrl_1__generic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:843:16 Ixctrl_1__generic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:847:17 Ixctrl_1__generic_call.[]=');
    _v = x;
  }
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:853:6 ctxCallCGenericCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__generic_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__generic_call() {
  p('fixture.dart:863:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:869:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

class Ixctrl_1__generic_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:878:16 Ixctrl_1__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:882:17 Ixctrl_1__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:893:8 CtxImplCGenericIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__generic_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:904:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:910:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixctrl_1__generic_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:920:16 Ixctrl_1__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:924:17 Ixctrl_1__generic_closure.[]=');
    _v = x;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:930:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:936:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:940:19 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__generic_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

class Ixctrl_1__iface_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:954:16 Ixctrl_1__iface_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:958:17 Ixctrl_1__iface_call.[]=');
    _v = x;
  }
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:964:6 ctxCallCIfaceCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__iface_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:979:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:986:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

class Ixctrl_1__iface_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:995:16 Ixctrl_1__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:999:17 Ixctrl_1__iface_generic.[]=');
    _v = x;
  }
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1005:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__iface_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:1021:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1028:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

class Ixctrl_1__iface_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1037:16 Ixctrl_1__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1041:17 Ixctrl_1__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:1052:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1055:21 func-lit');
      final a = 10;
      final u = ctxSrc;
      final b = Ixctrl_1__iface_closure();
      b[0] = a;
      final r = b[1];
      sink(r);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1068:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

class Ixctrl_1__closure_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1077:16 Ixctrl_1__closure_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1081:17 Ixctrl_1__closure_call.[]=');
    _v = x;
  }
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1087:6 ctxCallCClosureCallIn');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__closure_call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__closure_call() {
  p('fixture.dart:1097:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1100:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_1__closure_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1110:16 Ixctrl_1__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1114:17 Ixctrl_1__closure_generic.[]=');
    _v = x;
  }
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1120:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__closure_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1131:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1134:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_1__closure_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1144:16 Ixctrl_1__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1148:17 Ixctrl_1__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  void run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1159:8 CtxImplCClosureIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1170:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1173:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_1__field_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1184:16 Ixctrl_1__field_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1188:17 Ixctrl_1__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;
}

void ctrl_1__field_closure() {
  p('fixture.dart:1198:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1205:19 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__field_closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxClIn();
}

class Ixctrl_1__closure_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1219:16 Ixctrl_1__closure_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1223:17 Ixctrl_1__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:1233:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1236:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__closure_field();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixctrl_1__field_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1254:16 Ixctrl_1__field_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1258:17 Ixctrl_1__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1269:8 CtxImplCFieldIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__field_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:1284:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixctrl_1__iface_field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1297:16 Ixctrl_1__iface_field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1301:17 Ixctrl_1__iface_field.[]=');
    _v = x;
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
    p('fixture.dart:1316:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface_field();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1331:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

class Ixctrl_1__closure_closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1340:16 Ixctrl_1__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1344:17 Ixctrl_1__closure_closure.[]=');
    _v = x;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1350:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1353:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1356:21 func-lit');
      final a = 10;
      final u = ctxSrc;
      final b = Ixctrl_1__closure_closure();
      b[0] = a;
      final r = b[1];
      sink(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Ixctrl_1__iface_iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1372:16 Ixctrl_1__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1376:17 Ixctrl_1__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  void run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1387:8 CtxImplCIfaceIfaceIn.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__iface_iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:1403:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1411:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

class Ixctrl_1__generic_generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:1420:16 Ixctrl_1__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:1424:17 Ixctrl_1__generic_generic.[]=');
    _v = x;
  }
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1430:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__generic_generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1441:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1447:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

class Ixflow_store_load_string__call_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1456:19 Ixflow_store_load_string__call_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1460:17 Ixflow_store_load_string__call_generic.[]=');
    _v = x;
  }
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1466:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__call_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:1477:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_store_load_string__call_generic() {
  p('fixture.dart:1483:6 flow_store_load_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

class Ixflow_store_load_string__call_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1491:19 Ixflow_store_load_string__call_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1495:17 Ixflow_store_load_string__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1506:8 CtxImplSECallIfaceIn.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__call_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:1517:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_store_load_string__call_iface() {
  p('fixture.dart:1524:6 flow_store_load_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

class Ixflow_store_load_string__call_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1532:19 Ixflow_store_load_string__call_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1536:17 Ixflow_store_load_string__call_closure.[]=');
    _v = x;
  }
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:1542:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1545:19 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__call_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

void flow_store_load_string__call_closure() {
  p('fixture.dart:1557:6 flow_store_load_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

class Ixflow_store_load_string__generic_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1565:19 Ixflow_store_load_string__generic_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1569:17 Ixflow_store_load_string__generic_call.[]=');
    _v = x;
  }
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:1575:6 ctxCallSEGenericCallIn');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__generic_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void flow_store_load_string__generic_call() {
  p('fixture.dart:1585:6 flow_store_load_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1591:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

class Ixflow_store_load_string__generic_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1600:19 Ixflow_store_load_string__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1604:17 Ixflow_store_load_string__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1615:8 CtxImplSEGenericIfaceIn.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__generic_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void flow_store_load_string__generic_iface() {
  p('fixture.dart:1626:6 flow_store_load_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1632:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixflow_store_load_string__generic_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1642:19 Ixflow_store_load_string__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1646:17 Ixflow_store_load_string__generic_closure.[]=');
    _v = x;
  }
}

void flow_store_load_string__generic_closure() {
  p('fixture.dart:1652:6 flow_store_load_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1658:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1662:19 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__generic_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

class Ixflow_store_load_string__iface_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1676:19 Ixflow_store_load_string__iface_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1680:17 Ixflow_store_load_string__iface_call.[]=');
    _v = x;
  }
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1686:6 ctxCallSEIfaceCallIn');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__iface_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1701:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_store_load_string__iface_call() {
  p('fixture.dart:1708:6 flow_store_load_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__iface_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1717:19 Ixflow_store_load_string__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1721:17 Ixflow_store_load_string__iface_generic.[]=');
    _v = x;
  }
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1727:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__iface_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1743:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_store_load_string__iface_generic() {
  p('fixture.dart:1750:6 flow_store_load_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__iface_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1759:19 Ixflow_store_load_string__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1763:17 Ixflow_store_load_string__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1774:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1777:21 func-lit');
      final a = ctxSrc;
      final u = "c20";
      final b = Ixflow_store_load_string__iface_closure();
      b[0] = a;
      final r = b[1];
      sinkString(r);
    };
    ctxClIn();
  }
}

void flow_store_load_string__iface_closure() {
  p('fixture.dart:1790:6 flow_store_load_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__closure_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1799:19 Ixflow_store_load_string__closure_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1803:17 Ixflow_store_load_string__closure_call.[]=');
    _v = x;
  }
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1809:6 ctxCallSEClosureCallIn');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__closure_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void flow_store_load_string__closure_call() {
  p('fixture.dart:1819:6 flow_store_load_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1822:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load_string__closure_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1832:19 Ixflow_store_load_string__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1836:17 Ixflow_store_load_string__closure_generic.[]=');
    _v = x;
  }
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1842:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__closure_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void flow_store_load_string__closure_generic() {
  p('fixture.dart:1853:6 flow_store_load_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1856:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load_string__closure_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1866:19 Ixflow_store_load_string__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1870:17 Ixflow_store_load_string__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSEClosureIfaceIn {
  void run(String src);
}

class CtxImplSEClosureIfaceIn implements CtxRunnerSEClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1881:8 CtxImplSEClosureIfaceIn.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__closure_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void flow_store_load_string__closure_iface() {
  p('fixture.dart:1892:6 flow_store_load_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1895:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Ixflow_store_load_string__field_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1906:19 Ixflow_store_load_string__field_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1910:17 Ixflow_store_load_string__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_store_load_string__field_closure() {
  p('fixture.dart:1920:6 flow_store_load_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1927:19 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__field_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

class Ixflow_store_load_string__closure_field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1941:19 Ixflow_store_load_string__closure_field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1945:17 Ixflow_store_load_string__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_store_load_string__closure_field() {
  p('fixture.dart:1955:6 flow_store_load_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1958:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__closure_field();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxCl();
}

class Ixflow_store_load_string__field_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:1976:19 Ixflow_store_load_string__field_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:1980:17 Ixflow_store_load_string__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1991:8 CtxImplSEFieldIfaceIn.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__field_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_store_load_string__field_iface() {
  p('fixture.dart:2006:6 flow_store_load_string__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSEFieldIfaceIn ctxRIn = CtxImplSEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixflow_store_load_string__iface_field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2019:19 Ixflow_store_load_string__iface_field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2023:17 Ixflow_store_load_string__iface_field.[]=');
    _v = x;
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
    p('fixture.dart:2038:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__iface_field();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void flow_store_load_string__iface_field() {
  p('fixture.dart:2053:6 flow_store_load_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__closure_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2062:19 Ixflow_store_load_string__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2066:17 Ixflow_store_load_string__closure_closure.[]=');
    _v = x;
  }
}

void flow_store_load_string__closure_closure() {
  p('fixture.dart:2072:6 flow_store_load_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2075:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2078:21 func-lit');
      final a = ctxSrc;
      final u = "c20";
      final b = Ixflow_store_load_string__closure_closure();
      b[0] = a;
      final r = b[1];
      sinkString(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Ixflow_store_load_string__iface_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2094:19 Ixflow_store_load_string__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2098:17 Ixflow_store_load_string__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSEIfaceIfaceIn {
  void run(String src);
}

class CtxImplSEIfaceIfaceIn implements CtxRunnerSEIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2109:8 CtxImplSEIfaceIfaceIn.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__iface_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2125:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_store_load_string__iface_iface() {
  p('fixture.dart:2133:6 flow_store_load_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__generic_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2142:19 Ixflow_store_load_string__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2146:17 Ixflow_store_load_string__generic_generic.[]=');
    _v = x;
  }
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2152:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__generic_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void flow_store_load_string__generic_generic() {
  p('fixture.dart:2163:6 flow_store_load_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2169:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

class Ixctrl_2__call_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2178:19 Ixctrl_2__call_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2182:17 Ixctrl_2__call_generic.[]=');
    _v = x;
  }
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2188:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__call_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:2199:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:2205:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

class Ixctrl_2__call_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2213:19 Ixctrl_2__call_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2217:17 Ixctrl_2__call_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2228:8 CtxImplSCCallIfaceIn.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__call_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:2239:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:2246:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

class Ixctrl_2__call_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2254:19 Ixctrl_2__call_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2258:17 Ixctrl_2__call_closure.[]=');
    _v = x;
  }
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:2264:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2267:19 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__call_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:2279:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

class Ixctrl_2__generic_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2287:19 Ixctrl_2__generic_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2291:17 Ixctrl_2__generic_call.[]=');
    _v = x;
  }
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:2297:6 ctxCallSCGenericCallIn');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__generic_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctrl_2__generic_call() {
  p('fixture.dart:2307:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:2313:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

class Ixctrl_2__generic_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2322:19 Ixctrl_2__generic_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2326:17 Ixctrl_2__generic_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2337:8 CtxImplSCGenericIfaceIn.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__generic_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:2348:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:2354:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixctrl_2__generic_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2364:19 Ixctrl_2__generic_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2368:17 Ixctrl_2__generic_closure.[]=');
    _v = x;
  }
}

void ctrl_2__generic_closure() {
  p('fixture.dart:2374:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:2380:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2384:19 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__generic_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

class Ixctrl_2__iface_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2398:19 Ixctrl_2__iface_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2402:17 Ixctrl_2__iface_call.[]=');
    _v = x;
  }
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:2408:6 ctxCallSCIfaceCallIn');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__iface_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:2423:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:2430:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

class Ixctrl_2__iface_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2439:19 Ixctrl_2__iface_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2443:17 Ixctrl_2__iface_generic.[]=');
    _v = x;
  }
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2449:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__iface_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:2465:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:2472:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

class Ixctrl_2__iface_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2481:19 Ixctrl_2__iface_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2485:17 Ixctrl_2__iface_closure.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:2496:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2499:21 func-lit');
      final a = "c10";
      final u = ctxSrc;
      final b = Ixctrl_2__iface_closure();
      b[0] = a;
      final r = b[1];
      sinkString(r);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:2512:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

class Ixctrl_2__closure_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2521:19 Ixctrl_2__closure_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2525:17 Ixctrl_2__closure_call.[]=');
    _v = x;
  }
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:2531:6 ctxCallSCClosureCallIn');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__closure_call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctrl_2__closure_call() {
  p('fixture.dart:2541:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2544:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_2__closure_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2554:19 Ixctrl_2__closure_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2558:17 Ixctrl_2__closure_generic.[]=');
    _v = x;
  }
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2564:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__closure_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:2575:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2578:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_2__closure_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2588:19 Ixctrl_2__closure_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2592:17 Ixctrl_2__closure_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCClosureIfaceIn {
  void run(String src);
}

class CtxImplSCClosureIfaceIn implements CtxRunnerSCClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2603:8 CtxImplSCClosureIfaceIn.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__closure_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:2614:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2617:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSCClosureIfaceIn ctxRIn = CtxImplSCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Ixctrl_2__field_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2628:19 Ixctrl_2__field_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2632:17 Ixctrl_2__field_closure.[]=');
    _v = x;
  }
}

class CtxBoxSCFieldClosure {
  String f = "";
}

void ctrl_2__field_closure() {
  p('fixture.dart:2642:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2649:19 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__field_closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxClIn();
}

class Ixctrl_2__closure_field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2663:19 Ixctrl_2__closure_field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2667:17 Ixctrl_2__closure_field.[]=');
    _v = x;
  }
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:2677:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2680:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__closure_field();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxCl();
}

class Ixctrl_2__field_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2698:19 Ixctrl_2__field_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2702:17 Ixctrl_2__field_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2713:8 CtxImplSCFieldIfaceIn.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__field_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:2728:6 ctrl_2__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSCFieldIfaceIn ctxRIn = CtxImplSCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Ixctrl_2__iface_field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2741:19 Ixctrl_2__iface_field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2745:17 Ixctrl_2__iface_field.[]=');
    _v = x;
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
    p('fixture.dart:2760:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__iface_field();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:2775:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

class Ixctrl_2__closure_closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2784:19 Ixctrl_2__closure_closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2788:17 Ixctrl_2__closure_closure.[]=');
    _v = x;
  }
}

void ctrl_2__closure_closure() {
  p('fixture.dart:2794:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2797:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2800:21 func-lit');
      final a = "c10";
      final u = ctxSrc;
      final b = Ixctrl_2__closure_closure();
      b[0] = a;
      final r = b[1];
      sinkString(r);
    };
    ctxClIn();
  };
  ctxCl();
}

class Ixctrl_2__iface_iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2816:19 Ixctrl_2__iface_iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2820:17 Ixctrl_2__iface_iface.[]=');
    _v = x;
  }
}

abstract class CtxRunnerSCIfaceIfaceIn {
  void run(String src);
}

class CtxImplSCIfaceIfaceIn implements CtxRunnerSCIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2831:8 CtxImplSCIfaceIfaceIn.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__iface_iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2847:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:2855:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

class Ixctrl_2__generic_generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:2864:19 Ixctrl_2__generic_generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:2868:17 Ixctrl_2__generic_generic.[]=');
    _v = x;
  }
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2874:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__generic_generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:2885:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2891:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call_generic': flow_store_load__call_generic, 'flow_store_load__call_iface': flow_store_load__call_iface, 'flow_store_load__call_closure': flow_store_load__call_closure, 'flow_store_load__generic_call': flow_store_load__generic_call, 'flow_store_load__generic_iface': flow_store_load__generic_iface, 'flow_store_load__generic_closure': flow_store_load__generic_closure, 'flow_store_load__iface_call': flow_store_load__iface_call, 'flow_store_load__iface_generic': flow_store_load__iface_generic, 'flow_store_load__iface_closure': flow_store_load__iface_closure, 'flow_store_load__closure_call': flow_store_load__closure_call, 'flow_store_load__closure_generic': flow_store_load__closure_generic, 'flow_store_load__closure_iface': flow_store_load__closure_iface, 'flow_store_load__field_closure': flow_store_load__field_closure, 'flow_store_load__closure_field': flow_store_load__closure_field, 'flow_store_load__field_iface': flow_store_load__field_iface, 'flow_store_load__iface_field': flow_store_load__iface_field, 'flow_store_load__closure_closure': flow_store_load__closure_closure, 'flow_store_load__iface_iface': flow_store_load__iface_iface, 'flow_store_load__generic_generic': flow_store_load__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_store_load_string__call_generic': flow_store_load_string__call_generic, 'flow_store_load_string__call_iface': flow_store_load_string__call_iface, 'flow_store_load_string__call_closure': flow_store_load_string__call_closure, 'flow_store_load_string__generic_call': flow_store_load_string__generic_call, 'flow_store_load_string__generic_iface': flow_store_load_string__generic_iface, 'flow_store_load_string__generic_closure': flow_store_load_string__generic_closure, 'flow_store_load_string__iface_call': flow_store_load_string__iface_call, 'flow_store_load_string__iface_generic': flow_store_load_string__iface_generic, 'flow_store_load_string__iface_closure': flow_store_load_string__iface_closure, 'flow_store_load_string__closure_call': flow_store_load_string__closure_call, 'flow_store_load_string__closure_generic': flow_store_load_string__closure_generic, 'flow_store_load_string__closure_iface': flow_store_load_string__closure_iface, 'flow_store_load_string__field_closure': flow_store_load_string__field_closure, 'flow_store_load_string__closure_field': flow_store_load_string__closure_field, 'flow_store_load_string__field_iface': flow_store_load_string__field_iface, 'flow_store_load_string__iface_field': flow_store_load_string__iface_field, 'flow_store_load_string__closure_closure': flow_store_load_string__closure_closure, 'flow_store_load_string__iface_iface': flow_store_load_string__iface_iface, 'flow_store_load_string__generic_generic': flow_store_load_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
