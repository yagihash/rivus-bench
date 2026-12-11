import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:5 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:20:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_list_first__call_generic() {
  p('fixture.dart:27:6 flow_list_first__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:39:7 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:49:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_list_first__call_iface() {
  p('fixture.dart:57:6 flow_list_first__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:64:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:67:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_list_first__call_closure() {
  p('fixture.dart:79:6 flow_list_first__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:86:5 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void flow_list_first__generic_call() {
  p('fixture.dart:95:6 flow_list_first__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:102:5 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallEGenericCallIn(ctxSIn);
  return ctxRIn;
}

abstract class CtxRunnerEGenericIfaceIn {
  int run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:115:7 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

void flow_list_first__generic_iface() {
  p('fixture.dart:125:6 flow_list_first__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:132:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_list_first__generic_closure() {
  p('fixture.dart:141:6 flow_list_first__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:148:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:152:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:164:5 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:178:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_list_first__iface_call() {
  p('fixture.dart:186:6 flow_list_first__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:194:5 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:209:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_list_first__iface_generic() {
  p('fixture.dart:217:6 flow_list_first__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

abstract class CtxRunnerEIfaceClosure {
  int run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:230:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:233:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_list_first__iface_closure() {
  p('fixture.dart:246:6 flow_list_first__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:254:5 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void flow_list_first__closure_call() {
  p('fixture.dart:263:6 flow_list_first__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:276:5 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void flow_list_first__closure_generic() {
  p('fixture.dart:286:6 flow_list_first__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerEClosureIfaceIn {
  int run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:304:7 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

void flow_list_first__closure_iface() {
  p('fixture.dart:314:6 flow_list_first__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:317:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class CtxBoxEFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:331:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:334:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_list_first__field_closure() {
  p('fixture.dart:347:6 flow_list_first__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:359:8 CtxBoxEClosureFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    this.f = l[0] + l[1];
  }
}

void flow_list_first__closure_field() {
  p('fixture.dart:369:6 flow_list_first__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:372:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerEFieldIfaceIn {
  int run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:389:7 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:402:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_list_first__field_iface() {
  p('fixture.dart:411:6 flow_list_first__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:423:8 CtxBoxEIfaceFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    this.f = l[0] + l[1];
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:438:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_list_first__iface_field() {
  p('fixture.dart:448:6 flow_list_first__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void flow_list_first__closure_closure() {
  p('fixture.dart:456:6 flow_list_first__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:459:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:462:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerEIfaceIfaceIn {
  int run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:482:7 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:497:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_list_first__iface_iface() {
  p('fixture.dart:506:6 flow_list_first__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:514:5 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void flow_list_first__generic_generic() {
  p('fixture.dart:524:6 flow_list_first__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:531:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:539:5 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:549:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:556:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:568:7 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:578:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:586:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:593:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:596:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:608:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:615:5 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void ctrl_1__generic_call() {
  p('fixture.dart:624:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:631:5 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallCGenericCallIn(ctxSIn);
  return ctxRIn;
}

abstract class CtxRunnerCGenericIfaceIn {
  int run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:644:7 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:654:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:661:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__generic_closure() {
  p('fixture.dart:670:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:677:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:681:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:693:5 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:707:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:715:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:723:5 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:738:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:746:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

abstract class CtxRunnerCIfaceClosure {
  int run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:759:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:762:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:775:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:783:5 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void ctrl_1__closure_call() {
  p('fixture.dart:792:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:795:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:805:5 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void ctrl_1__closure_generic() {
  p('fixture.dart:815:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:818:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerCClosureIfaceIn {
  int run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:833:7 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:843:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:846:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class CtxBoxCFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:860:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:863:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:876:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:888:8 CtxBoxCClosureFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    this.f = l[0] + l[1];
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:898:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:901:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerCFieldIfaceIn {
  int run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:918:7 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:931:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:940:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:952:8 CtxBoxCIfaceFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    this.f = l[0] + l[1];
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:967:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:977:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:985:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:988:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:991:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final l = [a, b];
      return l[0] + l[1];
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerCIfaceIfaceIn {
  int run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1011:7 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    return l[0] + l[1];
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1026:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1035:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1043:5 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  return l[0] + l[1];
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1053:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1060:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_first__call_generic': flow_list_first__call_generic, 'flow_list_first__call_iface': flow_list_first__call_iface, 'flow_list_first__call_closure': flow_list_first__call_closure, 'flow_list_first__generic_call': flow_list_first__generic_call, 'flow_list_first__generic_iface': flow_list_first__generic_iface, 'flow_list_first__generic_closure': flow_list_first__generic_closure, 'flow_list_first__iface_call': flow_list_first__iface_call, 'flow_list_first__iface_generic': flow_list_first__iface_generic, 'flow_list_first__iface_closure': flow_list_first__iface_closure, 'flow_list_first__closure_call': flow_list_first__closure_call, 'flow_list_first__closure_generic': flow_list_first__closure_generic, 'flow_list_first__closure_iface': flow_list_first__closure_iface, 'flow_list_first__field_closure': flow_list_first__field_closure, 'flow_list_first__closure_field': flow_list_first__closure_field, 'flow_list_first__field_iface': flow_list_first__field_iface, 'flow_list_first__iface_field': flow_list_first__iface_field, 'flow_list_first__closure_closure': flow_list_first__closure_closure, 'flow_list_first__iface_iface': flow_list_first__iface_iface, 'flow_list_first__generic_generic': flow_list_first__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
