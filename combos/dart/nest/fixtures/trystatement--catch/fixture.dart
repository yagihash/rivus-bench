import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:27:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_try_assign__call_generic() {
  p('fixture.dart:33:6 flow_try_assign__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:44:8 CtxImplECallIfaceIn.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:61:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_try_assign__call_iface() {
  p('fixture.dart:68:6 flow_try_assign__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:74:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:77:19 func-lit');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

void flow_try_assign__call_closure() {
  p('fixture.dart:95:6 flow_try_assign__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:101:6 ctxCallEGenericCallIn');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_try_assign__generic_call() {
  p('fixture.dart:117:6 flow_try_assign__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:123:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:135:8 CtxImplEGenericIfaceIn.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void flow_try_assign__generic_iface() {
  p('fixture.dart:152:6 flow_try_assign__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:158:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_try_assign__generic_closure() {
  p('fixture.dart:166:6 flow_try_assign__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:172:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:176:19 func-lit');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:194:6 ctxCallEIfaceCallIn');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:215:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_try_assign__iface_call() {
  p('fixture.dart:222:6 flow_try_assign__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:229:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:251:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_try_assign__iface_generic() {
  p('fixture.dart:258:6 flow_try_assign__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:270:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:273:21 func-lit');
      int x;
      final c = 40;
      final u = 50;
      try {
        x = ctxSrc;
        if (c >= 0 && d()) {
          throw 20;
        }
      } catch (e) {
        x = 30;
      }
      sink(x);
    };
    ctxClIn();
  }
}

void flow_try_assign__iface_closure() {
  p('fixture.dart:292:6 flow_try_assign__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:299:6 ctxCallEClosureCallIn');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_try_assign__closure_call() {
  p('fixture.dart:315:6 flow_try_assign__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:318:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:326:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_try_assign__closure_generic() {
  p('fixture.dart:343:6 flow_try_assign__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:346:17 func-lit');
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
    p('fixture.dart:359:8 CtxImplEClosureIfaceIn.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void flow_try_assign__closure_iface() {
  p('fixture.dart:376:6 flow_try_assign__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:379:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_try_assign__field_closure() {
  p('fixture.dart:392:6 flow_try_assign__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:399:19 func-lit');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_try_assign__closure_field() {
  p('fixture.dart:421:6 flow_try_assign__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:424:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:451:8 CtxImplEFieldIfaceIn.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_try_assign__field_iface() {
  p('fixture.dart:472:6 flow_try_assign__field_iface');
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
    p('fixture.dart:492:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void flow_try_assign__iface_field() {
  p('fixture.dart:513:6 flow_try_assign__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

void flow_try_assign__closure_closure() {
  p('fixture.dart:520:6 flow_try_assign__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:523:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:526:21 func-lit');
      int x;
      final c = 40;
      final u = 50;
      try {
        x = ctxSrc;
        if (c >= 0 && d()) {
          throw 20;
        }
      } catch (e) {
        x = 30;
      }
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
    p('fixture.dart:551:8 CtxImplEIfaceIfaceIn.run');
    int x;
    final c = 40;
    final u = 50;
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:573:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_try_assign__iface_iface() {
  p('fixture.dart:581:6 flow_try_assign__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:588:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_try_assign__generic_generic() {
  p('fixture.dart:605:6 flow_try_assign__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:611:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:618:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:635:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:641:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:652:8 CtxImplCCallIfaceIn.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:669:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:676:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:682:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:685:19 func-lit');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:703:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:709:6 ctxCallCGenericCallIn');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctrl_1__generic_call() {
  p('fixture.dart:725:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:731:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:743:8 CtxImplCGenericIfaceIn.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:760:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:766:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__generic_closure() {
  p('fixture.dart:774:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:780:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:784:19 func-lit');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:802:6 ctxCallCIfaceCallIn');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:823:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:830:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:837:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:859:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:866:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:878:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:881:21 func-lit');
      int x;
      final c = 40;
      final u = ctxSrc;
      try {
        x = 10;
        if (c >= 0 && d()) {
          throw 20;
        }
      } catch (e) {
        x = 30;
      }
      sink(x);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:900:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:907:6 ctxCallCClosureCallIn');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctrl_1__closure_call() {
  p('fixture.dart:923:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:926:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:934:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:951:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:954:17 func-lit');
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
    p('fixture.dart:967:8 CtxImplCClosureIfaceIn.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:984:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:987:17 func-lit');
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
  p('fixture.dart:1000:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1007:19 func-lit');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxClIn();
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:1029:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1032:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1059:8 CtxImplCFieldIfaceIn.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:1080:6 ctrl_1__field_iface');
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
    p('fixture.dart:1100:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1121:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1128:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1131:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1134:21 func-lit');
      int x;
      final c = 40;
      final u = ctxSrc;
      try {
        x = 10;
        if (c >= 0 && d()) {
          throw 20;
        }
      } catch (e) {
        x = 30;
      }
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
    p('fixture.dart:1159:8 CtxImplCIfaceIfaceIn.run');
    int x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = 10;
      if (c >= 0 && d()) {
        throw 20;
      }
    } catch (e) {
      x = 30;
    }
    sink(x);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:1181:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1189:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1196:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1213:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1219:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1226:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:1243:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_try_assign_string__call_generic() {
  p('fixture.dart:1249:6 flow_try_assign_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1260:8 CtxImplSECallIfaceIn.run');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:1277:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_try_assign_string__call_iface() {
  p('fixture.dart:1284:6 flow_try_assign_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:1290:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1293:19 func-lit');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

void flow_try_assign_string__call_closure() {
  p('fixture.dart:1311:6 flow_try_assign_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:1317:6 ctxCallSEGenericCallIn');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void flow_try_assign_string__generic_call() {
  p('fixture.dart:1333:6 flow_try_assign_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1339:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1351:8 CtxImplSEGenericIfaceIn.run');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void flow_try_assign_string__generic_iface() {
  p('fixture.dart:1368:6 flow_try_assign_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1374:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_try_assign_string__generic_closure() {
  p('fixture.dart:1382:6 flow_try_assign_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1388:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1392:19 func-lit');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1410:6 ctxCallSEIfaceCallIn');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1431:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_try_assign_string__iface_call() {
  p('fixture.dart:1438:6 flow_try_assign_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1445:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1467:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_try_assign_string__iface_generic() {
  p('fixture.dart:1474:6 flow_try_assign_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1486:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1489:21 func-lit');
      String x;
      final c = 40;
      final u = "c50";
      try {
        x = ctxSrc;
        if (c >= 0 && d()) {
          throw "c20";
        }
      } catch (e) {
        x = "c30";
      }
      sinkString(x);
    };
    ctxClIn();
  }
}

void flow_try_assign_string__iface_closure() {
  p('fixture.dart:1508:6 flow_try_assign_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1515:6 ctxCallSEClosureCallIn');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void flow_try_assign_string__closure_call() {
  p('fixture.dart:1531:6 flow_try_assign_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1534:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1542:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void flow_try_assign_string__closure_generic() {
  p('fixture.dart:1559:6 flow_try_assign_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1562:17 func-lit');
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
    p('fixture.dart:1575:8 CtxImplSEClosureIfaceIn.run');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void flow_try_assign_string__closure_iface() {
  p('fixture.dart:1592:6 flow_try_assign_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1595:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_try_assign_string__field_closure() {
  p('fixture.dart:1608:6 flow_try_assign_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1615:19 func-lit');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_try_assign_string__closure_field() {
  p('fixture.dart:1637:6 flow_try_assign_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1640:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1667:8 CtxImplSEFieldIfaceIn.run');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_try_assign_string__field_iface() {
  p('fixture.dart:1688:6 flow_try_assign_string__field_iface');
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
    p('fixture.dart:1708:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void flow_try_assign_string__iface_field() {
  p('fixture.dart:1729:6 flow_try_assign_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

void flow_try_assign_string__closure_closure() {
  p('fixture.dart:1736:6 flow_try_assign_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1739:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1742:21 func-lit');
      String x;
      final c = 40;
      final u = "c50";
      try {
        x = ctxSrc;
        if (c >= 0 && d()) {
          throw "c20";
        }
      } catch (e) {
        x = "c30";
      }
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
    p('fixture.dart:1767:8 CtxImplSEIfaceIfaceIn.run');
    String x;
    final c = 40;
    final u = "c50";
    try {
      x = ctxSrc;
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1789:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_try_assign_string__iface_iface() {
  p('fixture.dart:1797:6 flow_try_assign_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1804:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void flow_try_assign_string__generic_generic() {
  p('fixture.dart:1821:6 flow_try_assign_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1827:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1834:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:1851:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:1857:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1868:8 CtxImplSCCallIfaceIn.run');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:1885:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:1892:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:1898:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1901:19 func-lit');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:1919:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:1925:6 ctxCallSCGenericCallIn');
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_2__generic_call() {
  p('fixture.dart:1941:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1947:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1959:8 CtxImplSCGenericIfaceIn.run');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:1976:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1982:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__generic_closure() {
  p('fixture.dart:1990:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1996:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2000:19 func-lit');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:2018:6 ctxCallSCIfaceCallIn');
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:2039:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:2046:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2053:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:2075:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:2082:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:2094:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2097:21 func-lit');
      String x;
      final c = 40;
      final u = ctxSrc;
      try {
        x = "c10";
        if (c >= 0 && d()) {
          throw "c20";
        }
      } catch (e) {
        x = "c30";
      }
      sinkString(x);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:2116:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:2123:6 ctxCallSCClosureCallIn');
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_2__closure_call() {
  p('fixture.dart:2139:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2142:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2150:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:2167:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2170:17 func-lit');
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
    p('fixture.dart:2183:8 CtxImplSCClosureIfaceIn.run');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:2200:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2203:17 func-lit');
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
  p('fixture.dart:2216:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2223:19 func-lit');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:2245:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2248:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2275:8 CtxImplSCFieldIfaceIn.run');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:2296:6 ctrl_2__field_iface');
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
    p('fixture.dart:2316:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:2337:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_2__closure_closure() {
  p('fixture.dart:2344:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2347:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2350:21 func-lit');
      String x;
      final c = 40;
      final u = ctxSrc;
      try {
        x = "c10";
        if (c >= 0 && d()) {
          throw "c20";
        }
      } catch (e) {
        x = "c30";
      }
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
    p('fixture.dart:2375:8 CtxImplSCIfaceIfaceIn.run');
    String x;
    final c = 40;
    final u = ctxSrc;
    try {
      x = "c10";
      if (c >= 0 && d()) {
        throw "c20";
      }
    } catch (e) {
      x = "c30";
    }
    sinkString(x);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2397:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:2405:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2412:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:2429:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2435:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_try_assign__call_generic': flow_try_assign__call_generic, 'flow_try_assign__call_iface': flow_try_assign__call_iface, 'flow_try_assign__call_closure': flow_try_assign__call_closure, 'flow_try_assign__generic_call': flow_try_assign__generic_call, 'flow_try_assign__generic_iface': flow_try_assign__generic_iface, 'flow_try_assign__generic_closure': flow_try_assign__generic_closure, 'flow_try_assign__iface_call': flow_try_assign__iface_call, 'flow_try_assign__iface_generic': flow_try_assign__iface_generic, 'flow_try_assign__iface_closure': flow_try_assign__iface_closure, 'flow_try_assign__closure_call': flow_try_assign__closure_call, 'flow_try_assign__closure_generic': flow_try_assign__closure_generic, 'flow_try_assign__closure_iface': flow_try_assign__closure_iface, 'flow_try_assign__field_closure': flow_try_assign__field_closure, 'flow_try_assign__closure_field': flow_try_assign__closure_field, 'flow_try_assign__field_iface': flow_try_assign__field_iface, 'flow_try_assign__iface_field': flow_try_assign__iface_field, 'flow_try_assign__closure_closure': flow_try_assign__closure_closure, 'flow_try_assign__iface_iface': flow_try_assign__iface_iface, 'flow_try_assign__generic_generic': flow_try_assign__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_try_assign_string__call_generic': flow_try_assign_string__call_generic, 'flow_try_assign_string__call_iface': flow_try_assign_string__call_iface, 'flow_try_assign_string__call_closure': flow_try_assign_string__call_closure, 'flow_try_assign_string__generic_call': flow_try_assign_string__generic_call, 'flow_try_assign_string__generic_iface': flow_try_assign_string__generic_iface, 'flow_try_assign_string__generic_closure': flow_try_assign_string__generic_closure, 'flow_try_assign_string__iface_call': flow_try_assign_string__iface_call, 'flow_try_assign_string__iface_generic': flow_try_assign_string__iface_generic, 'flow_try_assign_string__iface_closure': flow_try_assign_string__iface_closure, 'flow_try_assign_string__closure_call': flow_try_assign_string__closure_call, 'flow_try_assign_string__closure_generic': flow_try_assign_string__closure_generic, 'flow_try_assign_string__closure_iface': flow_try_assign_string__closure_iface, 'flow_try_assign_string__field_closure': flow_try_assign_string__field_closure, 'flow_try_assign_string__closure_field': flow_try_assign_string__closure_field, 'flow_try_assign_string__field_iface': flow_try_assign_string__field_iface, 'flow_try_assign_string__iface_field': flow_try_assign_string__iface_field, 'flow_try_assign_string__closure_closure': flow_try_assign_string__closure_closure, 'flow_try_assign_string__iface_iface': flow_try_assign_string__iface_iface, 'flow_try_assign_string__generic_generic': flow_try_assign_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
