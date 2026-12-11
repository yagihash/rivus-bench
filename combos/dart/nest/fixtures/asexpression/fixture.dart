import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:19:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_cast__call_generic() {
  p('fixture.dart:25:6 flow_cast__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:36:8 CtxImplECallIfaceIn.run');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:45:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_cast__call_iface() {
  p('fixture.dart:52:6 flow_cast__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:58:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:61:19 func-lit');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

void flow_cast__call_closure() {
  p('fixture.dart:71:6 flow_cast__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:77:6 ctxCallEGenericCallIn');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void flow_cast__generic_call() {
  p('fixture.dart:85:6 flow_cast__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:91:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:103:8 CtxImplEGenericIfaceIn.run');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

void flow_cast__generic_iface() {
  p('fixture.dart:112:6 flow_cast__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:118:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_cast__generic_closure() {
  p('fixture.dart:126:6 flow_cast__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:132:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:136:19 func-lit');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:146:6 ctxCallEIfaceCallIn');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:159:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_cast__iface_call() {
  p('fixture.dart:166:6 flow_cast__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:173:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:187:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_cast__iface_generic() {
  p('fixture.dart:194:6 flow_cast__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:206:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:209:21 func-lit');
      final u = 20;
      final Object o = ctxSrc;
      final x = o as int;
      sink(x);
    };
    ctxClIn();
  }
}

void flow_cast__iface_closure() {
  p('fixture.dart:220:6 flow_cast__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:227:6 ctxCallEClosureCallIn');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void flow_cast__closure_call() {
  p('fixture.dart:235:6 flow_cast__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:238:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:246:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void flow_cast__closure_generic() {
  p('fixture.dart:255:6 flow_cast__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:258:17 func-lit');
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
    p('fixture.dart:271:8 CtxImplEClosureIfaceIn.run');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

void flow_cast__closure_iface() {
  p('fixture.dart:280:6 flow_cast__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:283:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_cast__field_closure() {
  p('fixture.dart:296:6 flow_cast__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:303:19 func-lit');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_cast__closure_field() {
  p('fixture.dart:317:6 flow_cast__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:320:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxImplEFieldIfaceIn.run');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_cast__field_iface() {
  p('fixture.dart:352:6 flow_cast__field_iface');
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
    p('fixture.dart:372:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

void flow_cast__iface_field() {
  p('fixture.dart:385:6 flow_cast__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

void flow_cast__closure_closure() {
  p('fixture.dart:392:6 flow_cast__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:395:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:398:21 func-lit');
      final u = 20;
      final Object o = ctxSrc;
      final x = o as int;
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
    p('fixture.dart:415:8 CtxImplEIfaceIfaceIn.run');
    final u = 20;
    final Object o = ctxSrc;
    final x = o as int;
    sink(x);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:429:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_cast__iface_iface() {
  p('fixture.dart:437:6 flow_cast__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:444:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void flow_cast__generic_generic() {
  p('fixture.dart:453:6 flow_cast__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:459:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:466:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:475:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:481:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:492:8 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:501:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:508:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:514:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:517:19 func-lit');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:527:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:533:6 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctrl_1__generic_call() {
  p('fixture.dart:541:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:547:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:559:8 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:568:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:574:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__generic_closure() {
  p('fixture.dart:582:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:588:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:592:19 func-lit');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:602:6 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:615:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:622:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:629:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:643:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:650:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:662:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:665:21 func-lit');
      final u = ctxSrc;
      final Object o = 10;
      final x = o as int;
      sink(x);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:676:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:683:6 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctrl_1__closure_call() {
  p('fixture.dart:691:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:694:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:702:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:711:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:714:17 func-lit');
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
    p('fixture.dart:727:8 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:736:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:739:17 func-lit');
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
  p('fixture.dart:752:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:759:19 func-lit');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  };
  ctxClIn();
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:773:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:776:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:795:8 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:808:6 ctrl_1__field_iface');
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
    p('fixture.dart:828:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:841:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:848:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:851:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:854:21 func-lit');
      final u = ctxSrc;
      final Object o = 10;
      final x = o as int;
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
    p('fixture.dart:871:8 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final Object o = 10;
    final x = o as int;
    sink(x);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:885:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:893:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:900:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:909:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:915:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:922:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:931:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_cast_string__call_generic() {
  p('fixture.dart:937:6 flow_cast_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:948:8 CtxImplSECallIfaceIn.run');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:957:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_cast_string__call_iface() {
  p('fixture.dart:964:6 flow_cast_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:970:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:973:19 func-lit');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

void flow_cast_string__call_closure() {
  p('fixture.dart:983:6 flow_cast_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:989:6 ctxCallSEGenericCallIn');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void flow_cast_string__generic_call() {
  p('fixture.dart:997:6 flow_cast_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1003:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1015:8 CtxImplSEGenericIfaceIn.run');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

void flow_cast_string__generic_iface() {
  p('fixture.dart:1024:6 flow_cast_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1030:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_cast_string__generic_closure() {
  p('fixture.dart:1038:6 flow_cast_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1044:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1048:19 func-lit');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1058:6 ctxCallSEIfaceCallIn');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1071:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_cast_string__iface_call() {
  p('fixture.dart:1078:6 flow_cast_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1085:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1099:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_cast_string__iface_generic() {
  p('fixture.dart:1106:6 flow_cast_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1118:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1121:21 func-lit');
      final u = "c20";
      final Object o = ctxSrc;
      final x = o as String;
      sinkString(x);
    };
    ctxClIn();
  }
}

void flow_cast_string__iface_closure() {
  p('fixture.dart:1132:6 flow_cast_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1139:6 ctxCallSEClosureCallIn');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void flow_cast_string__closure_call() {
  p('fixture.dart:1147:6 flow_cast_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1150:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1158:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void flow_cast_string__closure_generic() {
  p('fixture.dart:1167:6 flow_cast_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1170:17 func-lit');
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
    p('fixture.dart:1183:8 CtxImplSEClosureIfaceIn.run');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

void flow_cast_string__closure_iface() {
  p('fixture.dart:1192:6 flow_cast_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1195:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_cast_string__field_closure() {
  p('fixture.dart:1208:6 flow_cast_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1215:19 func-lit');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_cast_string__closure_field() {
  p('fixture.dart:1229:6 flow_cast_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1232:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1251:8 CtxImplSEFieldIfaceIn.run');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_cast_string__field_iface() {
  p('fixture.dart:1264:6 flow_cast_string__field_iface');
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
    p('fixture.dart:1284:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

void flow_cast_string__iface_field() {
  p('fixture.dart:1297:6 flow_cast_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

void flow_cast_string__closure_closure() {
  p('fixture.dart:1304:6 flow_cast_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1307:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1310:21 func-lit');
      final u = "c20";
      final Object o = ctxSrc;
      final x = o as String;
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
    p('fixture.dart:1327:8 CtxImplSEIfaceIfaceIn.run');
    final u = "c20";
    final Object o = ctxSrc;
    final x = o as String;
    sinkString(x);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1341:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_cast_string__iface_iface() {
  p('fixture.dart:1349:6 flow_cast_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1356:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void flow_cast_string__generic_generic() {
  p('fixture.dart:1365:6 flow_cast_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1371:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1378:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:1387:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:1393:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1404:8 CtxImplSCCallIfaceIn.run');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:1413:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:1420:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:1426:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1429:19 func-lit');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:1439:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:1445:6 ctxCallSCGenericCallIn');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

void ctrl_2__generic_call() {
  p('fixture.dart:1453:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1459:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1471:8 CtxImplSCGenericIfaceIn.run');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:1480:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1486:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__generic_closure() {
  p('fixture.dart:1494:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1500:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1504:19 func-lit');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1514:6 ctxCallSCIfaceCallIn');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1527:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:1534:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1541:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1555:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:1562:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1574:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1577:21 func-lit');
      final u = ctxSrc;
      final Object o = "c10";
      final x = o as String;
      sinkString(x);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:1588:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:1595:6 ctxCallSCClosureCallIn');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

void ctrl_2__closure_call() {
  p('fixture.dart:1603:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1606:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1614:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:1623:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1626:17 func-lit');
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
    p('fixture.dart:1639:8 CtxImplSCClosureIfaceIn.run');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:1648:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1651:17 func-lit');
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
  p('fixture.dart:1664:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1671:19 func-lit');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:1685:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1688:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1707:8 CtxImplSCFieldIfaceIn.run');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:1720:6 ctrl_2__field_iface');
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
    p('fixture.dart:1740:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:1753:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_2__closure_closure() {
  p('fixture.dart:1760:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1763:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1766:21 func-lit');
      final u = ctxSrc;
      final Object o = "c10";
      final x = o as String;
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
    p('fixture.dart:1783:8 CtxImplSCIfaceIfaceIn.run');
    final u = ctxSrc;
    final Object o = "c10";
    final x = o as String;
    sinkString(x);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1797:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:1805:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1812:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:1821:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1827:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cast__call_generic': flow_cast__call_generic, 'flow_cast__call_iface': flow_cast__call_iface, 'flow_cast__call_closure': flow_cast__call_closure, 'flow_cast__generic_call': flow_cast__generic_call, 'flow_cast__generic_iface': flow_cast__generic_iface, 'flow_cast__generic_closure': flow_cast__generic_closure, 'flow_cast__iface_call': flow_cast__iface_call, 'flow_cast__iface_generic': flow_cast__iface_generic, 'flow_cast__iface_closure': flow_cast__iface_closure, 'flow_cast__closure_call': flow_cast__closure_call, 'flow_cast__closure_generic': flow_cast__closure_generic, 'flow_cast__closure_iface': flow_cast__closure_iface, 'flow_cast__field_closure': flow_cast__field_closure, 'flow_cast__closure_field': flow_cast__closure_field, 'flow_cast__field_iface': flow_cast__field_iface, 'flow_cast__iface_field': flow_cast__iface_field, 'flow_cast__closure_closure': flow_cast__closure_closure, 'flow_cast__iface_iface': flow_cast__iface_iface, 'flow_cast__generic_generic': flow_cast__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_cast_string__call_generic': flow_cast_string__call_generic, 'flow_cast_string__call_iface': flow_cast_string__call_iface, 'flow_cast_string__call_closure': flow_cast_string__call_closure, 'flow_cast_string__generic_call': flow_cast_string__generic_call, 'flow_cast_string__generic_iface': flow_cast_string__generic_iface, 'flow_cast_string__generic_closure': flow_cast_string__generic_closure, 'flow_cast_string__iface_call': flow_cast_string__iface_call, 'flow_cast_string__iface_generic': flow_cast_string__iface_generic, 'flow_cast_string__iface_closure': flow_cast_string__iface_closure, 'flow_cast_string__closure_call': flow_cast_string__closure_call, 'flow_cast_string__closure_generic': flow_cast_string__closure_generic, 'flow_cast_string__closure_iface': flow_cast_string__closure_iface, 'flow_cast_string__field_closure': flow_cast_string__field_closure, 'flow_cast_string__closure_field': flow_cast_string__closure_field, 'flow_cast_string__field_iface': flow_cast_string__field_iface, 'flow_cast_string__iface_field': flow_cast_string__iface_field, 'flow_cast_string__closure_closure': flow_cast_string__closure_closure, 'flow_cast_string__iface_iface': flow_cast_string__iface_iface, 'flow_cast_string__generic_generic': flow_cast_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
