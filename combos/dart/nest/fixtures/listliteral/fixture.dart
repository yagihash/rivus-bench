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
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:20:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_list_first__call_generic() {
  p('fixture.dart:26:6 flow_list_first__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:37:8 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:47:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_list_first__call_iface() {
  p('fixture.dart:54:6 flow_list_first__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:60:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:63:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

void flow_list_first__call_closure() {
  p('fixture.dart:74:6 flow_list_first__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:80:6 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_first__generic_call() {
  p('fixture.dart:89:6 flow_list_first__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:95:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:107:8 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void flow_list_first__generic_iface() {
  p('fixture.dart:117:6 flow_list_first__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:123:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_list_first__generic_closure() {
  p('fixture.dart:131:6 flow_list_first__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:137:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:141:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:152:6 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:166:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_list_first__iface_call() {
  p('fixture.dart:173:6 flow_list_first__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:180:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:195:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_list_first__iface_generic() {
  p('fixture.dart:202:6 flow_list_first__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:214:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:217:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final l = [a, b];
      sink(l[0] + l[1]);
    };
    ctxClIn();
  }
}

void flow_list_first__iface_closure() {
  p('fixture.dart:229:6 flow_list_first__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:236:6 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_first__closure_call() {
  p('fixture.dart:245:6 flow_list_first__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:248:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:256:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_first__closure_generic() {
  p('fixture.dart:266:6 flow_list_first__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:269:17 func-lit');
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
    p('fixture.dart:282:8 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void flow_list_first__closure_iface() {
  p('fixture.dart:292:6 flow_list_first__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:295:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_list_first__field_closure() {
  p('fixture.dart:308:6 flow_list_first__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:315:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_list_first__closure_field() {
  p('fixture.dart:330:6 flow_list_first__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:333:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:353:8 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_list_first__field_iface() {
  p('fixture.dart:367:6 flow_list_first__field_iface');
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
    p('fixture.dart:387:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void flow_list_first__iface_field() {
  p('fixture.dart:401:6 flow_list_first__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

void flow_list_first__closure_closure() {
  p('fixture.dart:408:6 flow_list_first__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:411:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:414:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final l = [a, b];
      sink(l[0] + l[1]);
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
    p('fixture.dart:432:8 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:447:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_list_first__iface_iface() {
  p('fixture.dart:455:6 flow_list_first__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:462:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void flow_list_first__generic_generic() {
  p('fixture.dart:472:6 flow_list_first__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:478:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:485:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:495:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:501:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:512:8 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:522:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:529:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:535:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:538:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:549:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:555:6 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctrl_1__generic_call() {
  p('fixture.dart:564:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:570:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:582:8 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:592:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:598:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__generic_closure() {
  p('fixture.dart:606:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:612:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:616:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:627:6 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:641:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:648:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:655:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:670:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:677:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:689:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:692:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final l = [a, b];
      sink(l[0] + l[1]);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:704:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:711:6 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctrl_1__closure_call() {
  p('fixture.dart:720:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:723:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:731:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:741:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:744:17 func-lit');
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
    p('fixture.dart:757:8 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:767:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:770:17 func-lit');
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
  p('fixture.dart:783:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:790:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxClIn();
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:805:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:808:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:828:8 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:842:6 ctrl_1__field_iface');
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
    p('fixture.dart:862:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:876:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:883:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:886:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:889:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final l = [a, b];
      sink(l[0] + l[1]);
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
    p('fixture.dart:907:8 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [a, b];
    sink(l[0] + l[1]);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:922:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:930:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:937:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:947:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:953:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:960:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:970:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_list_first_string__call_generic() {
  p('fixture.dart:976:6 flow_list_first_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:987:8 CtxImplSECallIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:997:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_list_first_string__call_iface() {
  p('fixture.dart:1004:6 flow_list_first_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:1010:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1013:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

void flow_list_first_string__call_closure() {
  p('fixture.dart:1024:6 flow_list_first_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:1030:6 ctxCallSEGenericCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void flow_list_first_string__generic_call() {
  p('fixture.dart:1039:6 flow_list_first_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1045:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1057:8 CtxImplSEGenericIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void flow_list_first_string__generic_iface() {
  p('fixture.dart:1067:6 flow_list_first_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1073:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_list_first_string__generic_closure() {
  p('fixture.dart:1081:6 flow_list_first_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1087:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1091:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1102:6 ctxCallSEIfaceCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1116:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_list_first_string__iface_call() {
  p('fixture.dart:1123:6 flow_list_first_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1130:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1145:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_list_first_string__iface_generic() {
  p('fixture.dart:1152:6 flow_list_first_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1164:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1167:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final l = [a, b];
      sinkString(l[0] + l[1]);
    };
    ctxClIn();
  }
}

void flow_list_first_string__iface_closure() {
  p('fixture.dart:1179:6 flow_list_first_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1186:6 ctxCallSEClosureCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void flow_list_first_string__closure_call() {
  p('fixture.dart:1195:6 flow_list_first_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1198:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1206:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void flow_list_first_string__closure_generic() {
  p('fixture.dart:1216:6 flow_list_first_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1219:17 func-lit');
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
    p('fixture.dart:1232:8 CtxImplSEClosureIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void flow_list_first_string__closure_iface() {
  p('fixture.dart:1242:6 flow_list_first_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1245:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_list_first_string__field_closure() {
  p('fixture.dart:1258:6 flow_list_first_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1265:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_list_first_string__closure_field() {
  p('fixture.dart:1280:6 flow_list_first_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1283:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1303:8 CtxImplSEFieldIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_list_first_string__field_iface() {
  p('fixture.dart:1317:6 flow_list_first_string__field_iface');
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
    p('fixture.dart:1337:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void flow_list_first_string__iface_field() {
  p('fixture.dart:1351:6 flow_list_first_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

void flow_list_first_string__closure_closure() {
  p('fixture.dart:1358:6 flow_list_first_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1361:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1364:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final l = [a, b];
      sinkString(l[0] + l[1]);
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
    p('fixture.dart:1382:8 CtxImplSEIfaceIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1397:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_list_first_string__iface_iface() {
  p('fixture.dart:1405:6 flow_list_first_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1412:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void flow_list_first_string__generic_generic() {
  p('fixture.dart:1422:6 flow_list_first_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1428:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1435:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:1445:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:1451:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1462:8 CtxImplSCCallIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:1472:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:1479:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:1485:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1488:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:1499:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:1505:6 ctxCallSCGenericCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctrl_2__generic_call() {
  p('fixture.dart:1514:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1520:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1532:8 CtxImplSCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:1542:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1548:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__generic_closure() {
  p('fixture.dart:1556:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1562:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1566:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1577:6 ctxCallSCIfaceCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1591:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:1598:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1605:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1620:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:1627:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1639:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1642:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final l = [a, b];
      sinkString(l[0] + l[1]);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:1654:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:1661:6 ctxCallSCClosureCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctrl_2__closure_call() {
  p('fixture.dart:1670:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1673:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1681:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:1691:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1694:17 func-lit');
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
    p('fixture.dart:1707:8 CtxImplSCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:1717:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1720:17 func-lit');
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
  p('fixture.dart:1733:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1740:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxClIn();
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:1755:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1758:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  };
  ctxCl();
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1778:8 CtxImplSCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:1792:6 ctrl_2__field_iface');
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
    p('fixture.dart:1812:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:1826:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_2__closure_closure() {
  p('fixture.dart:1833:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1836:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1839:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final l = [a, b];
      sinkString(l[0] + l[1]);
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
    p('fixture.dart:1857:8 CtxImplSCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = [a, b];
    sinkString(l[0] + l[1]);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1872:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:1880:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1887:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = [a, b];
  sinkString(l[0] + l[1]);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:1897:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1903:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_first__call_generic': flow_list_first__call_generic, 'flow_list_first__call_iface': flow_list_first__call_iface, 'flow_list_first__call_closure': flow_list_first__call_closure, 'flow_list_first__generic_call': flow_list_first__generic_call, 'flow_list_first__generic_iface': flow_list_first__generic_iface, 'flow_list_first__generic_closure': flow_list_first__generic_closure, 'flow_list_first__iface_call': flow_list_first__iface_call, 'flow_list_first__iface_generic': flow_list_first__iface_generic, 'flow_list_first__iface_closure': flow_list_first__iface_closure, 'flow_list_first__closure_call': flow_list_first__closure_call, 'flow_list_first__closure_generic': flow_list_first__closure_generic, 'flow_list_first__closure_iface': flow_list_first__closure_iface, 'flow_list_first__field_closure': flow_list_first__field_closure, 'flow_list_first__closure_field': flow_list_first__closure_field, 'flow_list_first__field_iface': flow_list_first__field_iface, 'flow_list_first__iface_field': flow_list_first__iface_field, 'flow_list_first__closure_closure': flow_list_first__closure_closure, 'flow_list_first__iface_iface': flow_list_first__iface_iface, 'flow_list_first__generic_generic': flow_list_first__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_list_first_string__call_generic': flow_list_first_string__call_generic, 'flow_list_first_string__call_iface': flow_list_first_string__call_iface, 'flow_list_first_string__call_closure': flow_list_first_string__call_closure, 'flow_list_first_string__generic_call': flow_list_first_string__generic_call, 'flow_list_first_string__generic_iface': flow_list_first_string__generic_iface, 'flow_list_first_string__generic_closure': flow_list_first_string__generic_closure, 'flow_list_first_string__iface_call': flow_list_first_string__iface_call, 'flow_list_first_string__iface_generic': flow_list_first_string__iface_generic, 'flow_list_first_string__iface_closure': flow_list_first_string__iface_closure, 'flow_list_first_string__closure_call': flow_list_first_string__closure_call, 'flow_list_first_string__closure_generic': flow_list_first_string__closure_generic, 'flow_list_first_string__closure_iface': flow_list_first_string__closure_iface, 'flow_list_first_string__field_closure': flow_list_first_string__field_closure, 'flow_list_first_string__closure_field': flow_list_first_string__closure_field, 'flow_list_first_string__field_iface': flow_list_first_string__field_iface, 'flow_list_first_string__iface_field': flow_list_first_string__iface_field, 'flow_list_first_string__closure_closure': flow_list_first_string__closure_closure, 'flow_list_first_string__iface_iface': flow_list_first_string__iface_iface, 'flow_list_first_string__generic_generic': flow_list_first_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
