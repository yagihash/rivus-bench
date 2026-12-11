import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:5 ctxGenECallGenericIn');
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
  return x;
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:27:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_try_assign__call_generic() {
  p('fixture.dart:34:6 flow_try_assign__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:46:7 CtxImplECallIfaceIn.run');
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
    return x;
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:63:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_try_assign__call_iface() {
  p('fixture.dart:71:6 flow_try_assign__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:78:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:81:19 func-lit');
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
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_try_assign__call_closure() {
  p('fixture.dart:100:6 flow_try_assign__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:107:5 ctxCallEGenericCallIn');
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
  return x;
}

void flow_try_assign__generic_call() {
  p('fixture.dart:123:6 flow_try_assign__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:130:5 ctxGenEGenericCall');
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
    p('fixture.dart:143:7 CtxImplEGenericIfaceIn.run');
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
    return x;
  }
}

void flow_try_assign__generic_iface() {
  p('fixture.dart:160:6 flow_try_assign__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:167:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_try_assign__generic_closure() {
  p('fixture.dart:176:6 flow_try_assign__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:183:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:187:19 func-lit');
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
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:206:5 ctxCallEIfaceCallIn');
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
  return x;
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:227:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_try_assign__iface_call() {
  p('fixture.dart:235:6 flow_try_assign__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:243:5 ctxGenEIfaceGenericIn');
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
  return x;
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:265:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_try_assign__iface_generic() {
  p('fixture.dart:273:6 flow_try_assign__iface_generic');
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
    p('fixture.dart:286:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:289:21 func-lit');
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
      return x;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_try_assign__iface_closure() {
  p('fixture.dart:309:6 flow_try_assign__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:317:5 ctxCallEClosureCallIn');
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
  return x;
}

void flow_try_assign__closure_call() {
  p('fixture.dart:333:6 flow_try_assign__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:336:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:346:5 ctxGenEClosureGenericIn');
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
  return x;
}

void flow_try_assign__closure_generic() {
  p('fixture.dart:363:6 flow_try_assign__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:366:17 func-lit');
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
    p('fixture.dart:381:7 CtxImplEClosureIfaceIn.run');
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
    return x;
  }
}

void flow_try_assign__closure_iface() {
  p('fixture.dart:398:6 flow_try_assign__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:401:17 func-lit');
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
    p('fixture.dart:415:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:418:21 func-lit');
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
      return x;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_try_assign__field_closure() {
  p('fixture.dart:438:6 flow_try_assign__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:450:8 CtxBoxEClosureFieldIn.run');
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
    this.f = x;
  }
}

void flow_try_assign__closure_field() {
  p('fixture.dart:467:6 flow_try_assign__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:470:17 func-lit');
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
    p('fixture.dart:487:7 CtxImplEFieldIfaceIn.run');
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
    return x;
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:507:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_try_assign__field_iface() {
  p('fixture.dart:516:6 flow_try_assign__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:528:8 CtxBoxEIfaceFieldIn.run');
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
    this.f = x;
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:550:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_try_assign__iface_field() {
  p('fixture.dart:560:6 flow_try_assign__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void flow_try_assign__closure_closure() {
  p('fixture.dart:568:6 flow_try_assign__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:571:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:574:21 func-lit');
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
      return x;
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
    p('fixture.dart:601:7 CtxImplEIfaceIfaceIn.run');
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
    return x;
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:623:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_try_assign__iface_iface() {
  p('fixture.dart:632:6 flow_try_assign__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:640:5 ctxGenEGenericGenericIn');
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
  return x;
}

void flow_try_assign__generic_generic() {
  p('fixture.dart:657:6 flow_try_assign__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:664:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:672:5 ctxGenCCallGenericIn');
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
  return x;
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:689:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:696:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:708:7 CtxImplCCallIfaceIn.run');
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
    return x;
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:725:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:733:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:740:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:743:19 func-lit');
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
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:762:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:769:5 ctxCallCGenericCallIn');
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
  return x;
}

void ctrl_1__generic_call() {
  p('fixture.dart:785:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:792:5 ctxGenCGenericCall');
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
    p('fixture.dart:805:7 CtxImplCGenericIfaceIn.run');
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
    return x;
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:822:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:829:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__generic_closure() {
  p('fixture.dart:838:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:845:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:849:19 func-lit');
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
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:868:5 ctxCallCIfaceCallIn');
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
  return x;
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:889:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:897:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:905:5 ctxGenCIfaceGenericIn');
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
  return x;
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:927:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:935:6 ctrl_1__iface_generic');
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
    p('fixture.dart:948:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:951:21 func-lit');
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
      return x;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:971:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:979:5 ctxCallCClosureCallIn');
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
  return x;
}

void ctrl_1__closure_call() {
  p('fixture.dart:995:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:998:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1008:5 ctxGenCClosureGenericIn');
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
  return x;
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1025:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1028:17 func-lit');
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
    p('fixture.dart:1043:7 CtxImplCClosureIfaceIn.run');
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
    return x;
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1060:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1063:17 func-lit');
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
    p('fixture.dart:1077:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1080:21 func-lit');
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
      return x;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:1100:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1112:8 CtxBoxCClosureFieldIn.run');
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
    this.f = x;
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:1129:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1132:17 func-lit');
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
    p('fixture.dart:1149:7 CtxImplCFieldIfaceIn.run');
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
    return x;
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1169:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:1178:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1190:8 CtxBoxCIfaceFieldIn.run');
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
    this.f = x;
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:1212:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1222:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1230:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1233:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1236:21 func-lit');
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
      return x;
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
    p('fixture.dart:1263:7 CtxImplCIfaceIfaceIn.run');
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
    return x;
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1285:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1294:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1302:5 ctxGenCGenericGenericIn');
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
  return x;
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1319:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1326:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_try_assign__call_generic': flow_try_assign__call_generic, 'flow_try_assign__call_iface': flow_try_assign__call_iface, 'flow_try_assign__call_closure': flow_try_assign__call_closure, 'flow_try_assign__generic_call': flow_try_assign__generic_call, 'flow_try_assign__generic_iface': flow_try_assign__generic_iface, 'flow_try_assign__generic_closure': flow_try_assign__generic_closure, 'flow_try_assign__iface_call': flow_try_assign__iface_call, 'flow_try_assign__iface_generic': flow_try_assign__iface_generic, 'flow_try_assign__iface_closure': flow_try_assign__iface_closure, 'flow_try_assign__closure_call': flow_try_assign__closure_call, 'flow_try_assign__closure_generic': flow_try_assign__closure_generic, 'flow_try_assign__closure_iface': flow_try_assign__closure_iface, 'flow_try_assign__field_closure': flow_try_assign__field_closure, 'flow_try_assign__closure_field': flow_try_assign__closure_field, 'flow_try_assign__field_iface': flow_try_assign__field_iface, 'flow_try_assign__iface_field': flow_try_assign__iface_field, 'flow_try_assign__closure_closure': flow_try_assign__closure_closure, 'flow_try_assign__iface_iface': flow_try_assign__iface_iface, 'flow_try_assign__generic_generic': flow_try_assign__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
