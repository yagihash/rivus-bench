import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:18:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_left__call_generic() {
  p('fixture.dart:24:6 flow_left__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:35:8 CtxImplECallIfaceIn.run');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:43:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_left__call_iface() {
  p('fixture.dart:50:6 flow_left__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:56:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:59:19 func-lit');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  };
  ctxClIn();
}

void flow_left__call_closure() {
  p('fixture.dart:68:6 flow_left__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:74:6 ctxCallEGenericCallIn');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void flow_left__generic_call() {
  p('fixture.dart:81:6 flow_left__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:87:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:99:8 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

void flow_left__generic_iface() {
  p('fixture.dart:107:6 flow_left__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:113:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_left__generic_closure() {
  p('fixture.dart:121:6 flow_left__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:127:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:131:19 func-lit');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  };
  ctxClIn();
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:140:6 ctxCallEIfaceCallIn');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:152:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_left__iface_call() {
  p('fixture.dart:159:6 flow_left__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:166:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:179:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_left__iface_generic() {
  p('fixture.dart:186:6 flow_left__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:198:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:201:21 func-lit');
      final u = 30;
      final x = ctxSrc + 20;
      sink(x);
    };
    ctxClIn();
  }
}

void flow_left__iface_closure() {
  p('fixture.dart:211:6 flow_left__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:218:6 ctxCallEClosureCallIn');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void flow_left__closure_call() {
  p('fixture.dart:225:6 flow_left__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:228:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:236:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void flow_left__closure_generic() {
  p('fixture.dart:244:6 flow_left__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

abstract class CtxRunnerEClosureIfaceIn {
  void run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:260:8 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

void flow_left__closure_iface() {
  p('fixture.dart:268:6 flow_left__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:271:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_left__field_closure() {
  p('fixture.dart:284:6 flow_left__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:291:19 func-lit');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  };
  ctxClIn();
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_left__closure_field() {
  p('fixture.dart:304:6 flow_left__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:307:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:325:8 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_left__field_iface() {
  p('fixture.dart:337:6 flow_left__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class CtxBoxEIfaceFieldIn {
  int f = 0;
}

abstract class CtxRunnerEIfaceField {
  void run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  void run(int ctxArg) {
    p('fixture.dart:357:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

void flow_left__iface_field() {
  p('fixture.dart:369:6 flow_left__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

void flow_left__closure_closure() {
  p('fixture.dart:376:6 flow_left__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:379:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:382:21 func-lit');
      final u = 30;
      final x = ctxSrc + 20;
      sink(x);
    };
    ctxClIn();
  };
  ctxCl();
}

abstract class CtxRunnerEIfaceIfaceIn {
  void run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:398:8 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final x = ctxSrc + 20;
    sink(x);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:411:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_left__iface_iface() {
  p('fixture.dart:419:6 flow_left__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:426:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void flow_left__generic_generic() {
  p('fixture.dart:434:6 flow_left__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:440:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:447:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:455:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:461:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:472:8 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:480:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:487:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:493:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:496:19 func-lit');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:505:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:511:6 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctrl_1__generic_call() {
  p('fixture.dart:518:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:524:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:536:8 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:544:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:550:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__generic_closure() {
  p('fixture.dart:558:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:564:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:568:19 func-lit');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  };
  ctxClIn();
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:577:6 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:589:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:596:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:603:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:616:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:623:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:635:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:638:21 func-lit');
      final u = ctxSrc;
      final x = 10 + 20;
      sink(x);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:648:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:655:6 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctrl_1__closure_call() {
  p('fixture.dart:662:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:665:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:673:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:681:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:684:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

abstract class CtxRunnerCClosureIfaceIn {
  void run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:697:8 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:705:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:708:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxCFieldClosure {
  int f = 0;
}

void ctrl_1__field_closure() {
  p('fixture.dart:721:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:728:19 func-lit');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  };
  ctxClIn();
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:741:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:744:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:762:8 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:774:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class CtxBoxCIfaceFieldIn {
  int f = 0;
}

abstract class CtxRunnerCIfaceField {
  void run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  void run(int ctxArg) {
    p('fixture.dart:794:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:806:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:813:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:816:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:819:21 func-lit');
      final u = ctxSrc;
      final x = 10 + 20;
      sink(x);
    };
    ctxClIn();
  };
  ctxCl();
}

abstract class CtxRunnerCIfaceIfaceIn {
  void run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:835:8 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final x = 10 + 20;
    sink(x);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:848:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:856:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:863:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:871:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:877:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:884:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:892:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_left_string__call_generic() {
  p('fixture.dart:898:6 flow_left_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:909:8 CtxImplSECallIfaceIn.run');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:917:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_left_string__call_iface() {
  p('fixture.dart:924:6 flow_left_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:930:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:933:19 func-lit');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  };
  ctxClIn();
}

void flow_left_string__call_closure() {
  p('fixture.dart:942:6 flow_left_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:948:6 ctxCallSEGenericCallIn');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void flow_left_string__generic_call() {
  p('fixture.dart:955:6 flow_left_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:961:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:973:8 CtxImplSEGenericIfaceIn.run');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

void flow_left_string__generic_iface() {
  p('fixture.dart:981:6 flow_left_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:987:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_left_string__generic_closure() {
  p('fixture.dart:995:6 flow_left_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1001:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1005:19 func-lit');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1014:6 ctxCallSEIfaceCallIn');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1026:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_left_string__iface_call() {
  p('fixture.dart:1033:6 flow_left_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1040:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1053:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_left_string__iface_generic() {
  p('fixture.dart:1060:6 flow_left_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1072:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1075:21 func-lit');
      final u = "c30";
      final x = ctxSrc + "c20";
      sinkString(x);
    };
    ctxClIn();
  }
}

void flow_left_string__iface_closure() {
  p('fixture.dart:1085:6 flow_left_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1092:6 ctxCallSEClosureCallIn');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void flow_left_string__closure_call() {
  p('fixture.dart:1099:6 flow_left_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1102:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1110:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void flow_left_string__closure_generic() {
  p('fixture.dart:1118:6 flow_left_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1121:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

abstract class CtxRunnerSEClosureIfaceIn {
  void run(String src);
}

class CtxImplSEClosureIfaceIn implements CtxRunnerSEClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1134:8 CtxImplSEClosureIfaceIn.run');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

void flow_left_string__closure_iface() {
  p('fixture.dart:1142:6 flow_left_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1145:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_left_string__field_closure() {
  p('fixture.dart:1158:6 flow_left_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1165:19 func-lit');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_left_string__closure_field() {
  p('fixture.dart:1178:6 flow_left_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1181:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1199:8 CtxImplSEFieldIfaceIn.run');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_left_string__field_iface() {
  p('fixture.dart:1211:6 flow_left_string__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSEFieldIfaceIn ctxRIn = CtxImplSEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class CtxBoxSEIfaceFieldIn {
  String f = "";
}

abstract class CtxRunnerSEIfaceField {
  void run(String src);
}

class CtxImplSEIfaceField implements CtxRunnerSEIfaceField {
  void run(String ctxArg) {
    p('fixture.dart:1231:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

void flow_left_string__iface_field() {
  p('fixture.dart:1243:6 flow_left_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

void flow_left_string__closure_closure() {
  p('fixture.dart:1250:6 flow_left_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1253:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1256:21 func-lit');
      final u = "c30";
      final x = ctxSrc + "c20";
      sinkString(x);
    };
    ctxClIn();
  };
  ctxCl();
}

abstract class CtxRunnerSEIfaceIfaceIn {
  void run(String src);
}

class CtxImplSEIfaceIfaceIn implements CtxRunnerSEIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1272:8 CtxImplSEIfaceIfaceIn.run');
    final u = "c30";
    final x = ctxSrc + "c20";
    sinkString(x);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1285:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_left_string__iface_iface() {
  p('fixture.dart:1293:6 flow_left_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1300:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void flow_left_string__generic_generic() {
  p('fixture.dart:1308:6 flow_left_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1314:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1321:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:1329:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:1335:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1346:8 CtxImplSCCallIfaceIn.run');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:1354:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:1361:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:1367:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1370:19 func-lit');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:1379:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:1385:6 ctxCallSCGenericCallIn');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

void ctrl_2__generic_call() {
  p('fixture.dart:1392:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1398:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1410:8 CtxImplSCGenericIfaceIn.run');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:1418:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1424:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__generic_closure() {
  p('fixture.dart:1432:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1438:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1442:19 func-lit');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1451:6 ctxCallSCIfaceCallIn');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1463:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:1470:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1477:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1490:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:1497:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1509:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1512:21 func-lit');
      final u = ctxSrc;
      final x = "c10" + "c20";
      sinkString(x);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:1522:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:1529:6 ctxCallSCClosureCallIn');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

void ctrl_2__closure_call() {
  p('fixture.dart:1536:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1539:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1547:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:1555:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1558:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

abstract class CtxRunnerSCClosureIfaceIn {
  void run(String src);
}

class CtxImplSCClosureIfaceIn implements CtxRunnerSCClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1571:8 CtxImplSCClosureIfaceIn.run');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:1579:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1582:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSCClosureIfaceIn ctxRIn = CtxImplSCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSCFieldClosure {
  String f = "";
}

void ctrl_2__field_closure() {
  p('fixture.dart:1595:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1602:19 func-lit');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:1615:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1618:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1636:8 CtxImplSCFieldIfaceIn.run');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:1648:6 ctrl_2__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSCFieldIfaceIn ctxRIn = CtxImplSCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class CtxBoxSCIfaceFieldIn {
  String f = "";
}

abstract class CtxRunnerSCIfaceField {
  void run(String src);
}

class CtxImplSCIfaceField implements CtxRunnerSCIfaceField {
  void run(String ctxArg) {
    p('fixture.dart:1668:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:1680:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_2__closure_closure() {
  p('fixture.dart:1687:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1690:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1693:21 func-lit');
      final u = ctxSrc;
      final x = "c10" + "c20";
      sinkString(x);
    };
    ctxClIn();
  };
  ctxCl();
}

abstract class CtxRunnerSCIfaceIfaceIn {
  void run(String src);
}

class CtxImplSCIfaceIfaceIn implements CtxRunnerSCIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1709:8 CtxImplSCIfaceIfaceIn.run');
    final u = ctxSrc;
    final x = "c10" + "c20";
    sinkString(x);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1722:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:1730:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1737:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:1745:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1751:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call_generic': flow_left__call_generic, 'flow_left__call_iface': flow_left__call_iface, 'flow_left__call_closure': flow_left__call_closure, 'flow_left__generic_call': flow_left__generic_call, 'flow_left__generic_iface': flow_left__generic_iface, 'flow_left__generic_closure': flow_left__generic_closure, 'flow_left__iface_call': flow_left__iface_call, 'flow_left__iface_generic': flow_left__iface_generic, 'flow_left__iface_closure': flow_left__iface_closure, 'flow_left__closure_call': flow_left__closure_call, 'flow_left__closure_generic': flow_left__closure_generic, 'flow_left__closure_iface': flow_left__closure_iface, 'flow_left__field_closure': flow_left__field_closure, 'flow_left__closure_field': flow_left__closure_field, 'flow_left__field_iface': flow_left__field_iface, 'flow_left__iface_field': flow_left__iface_field, 'flow_left__closure_closure': flow_left__closure_closure, 'flow_left__iface_iface': flow_left__iface_iface, 'flow_left__generic_generic': flow_left__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_left_string__call_generic': flow_left_string__call_generic, 'flow_left_string__call_iface': flow_left_string__call_iface, 'flow_left_string__call_closure': flow_left_string__call_closure, 'flow_left_string__generic_call': flow_left_string__generic_call, 'flow_left_string__generic_iface': flow_left_string__generic_iface, 'flow_left_string__generic_closure': flow_left_string__generic_closure, 'flow_left_string__iface_call': flow_left_string__iface_call, 'flow_left_string__iface_generic': flow_left_string__iface_generic, 'flow_left_string__iface_closure': flow_left_string__iface_closure, 'flow_left_string__closure_call': flow_left_string__closure_call, 'flow_left_string__closure_generic': flow_left_string__closure_generic, 'flow_left_string__closure_iface': flow_left_string__closure_iface, 'flow_left_string__field_closure': flow_left_string__field_closure, 'flow_left_string__closure_field': flow_left_string__closure_field, 'flow_left_string__field_iface': flow_left_string__field_iface, 'flow_left_string__iface_field': flow_left_string__iface_field, 'flow_left_string__closure_closure': flow_left_string__closure_closure, 'flow_left_string__iface_iface': flow_left_string__iface_iface, 'flow_left_string__generic_generic': flow_left_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
