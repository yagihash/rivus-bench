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
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:21:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_eq_right__call_generic() {
  p('fixture.dart:28:6 flow_eq_right__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:40:7 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:51:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_eq_right__call_iface() {
  p('fixture.dart:59:6 flow_eq_right__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:66:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:69:19 func-lit');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_eq_right__call_closure() {
  p('fixture.dart:82:6 flow_eq_right__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:89:5 ctxCallEGenericCallIn');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__generic_call() {
  p('fixture.dart:99:6 flow_eq_right__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:106:5 ctxGenEGenericCall');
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
    p('fixture.dart:119:7 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

void flow_eq_right__generic_iface() {
  p('fixture.dart:130:6 flow_eq_right__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:137:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_eq_right__generic_closure() {
  p('fixture.dart:146:6 flow_eq_right__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:153:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:157:19 func-lit');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:170:5 ctxCallEIfaceCallIn');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:185:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_eq_right__iface_call() {
  p('fixture.dart:193:6 flow_eq_right__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:201:5 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:217:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_eq_right__iface_generic() {
  p('fixture.dart:225:6 flow_eq_right__iface_generic');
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
    p('fixture.dart:238:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:241:21 func-lit');
      final u = 30;
      final a = 10;
      final b = ctxSrc;
      var x = a;
      x = b;
      return x;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_eq_right__iface_closure() {
  p('fixture.dart:255:6 flow_eq_right__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:263:5 ctxCallEClosureCallIn');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__closure_call() {
  p('fixture.dart:273:6 flow_eq_right__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:276:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:286:5 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__closure_generic() {
  p('fixture.dart:297:6 flow_eq_right__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:300:17 func-lit');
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
    p('fixture.dart:315:7 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

void flow_eq_right__closure_iface() {
  p('fixture.dart:326:6 flow_eq_right__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:329:17 func-lit');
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
    p('fixture.dart:343:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:346:21 func-lit');
      final u = 30;
      final a = 10;
      final b = ctxSrc;
      var x = a;
      x = b;
      return x;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_eq_right__field_closure() {
  p('fixture.dart:360:6 flow_eq_right__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:372:8 CtxBoxEClosureFieldIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    this.f = x;
  }
}

void flow_eq_right__closure_field() {
  p('fixture.dart:383:6 flow_eq_right__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:386:17 func-lit');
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
    p('fixture.dart:403:7 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:417:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_eq_right__field_iface() {
  p('fixture.dart:426:6 flow_eq_right__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:438:8 CtxBoxEIfaceFieldIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    this.f = x;
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:454:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_eq_right__iface_field() {
  p('fixture.dart:464:6 flow_eq_right__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void flow_eq_right__closure_closure() {
  p('fixture.dart:472:6 flow_eq_right__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:475:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:478:21 func-lit');
      final u = 30;
      final a = 10;
      final b = ctxSrc;
      var x = a;
      x = b;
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
    p('fixture.dart:499:7 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:515:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_eq_right__iface_iface() {
  p('fixture.dart:524:6 flow_eq_right__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:532:5 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__generic_generic() {
  p('fixture.dart:543:6 flow_eq_right__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:550:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:558:5 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:569:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:576:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:588:7 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:599:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:607:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:614:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:617:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:630:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:637:5 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__generic_call() {
  p('fixture.dart:647:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:654:5 ctxGenCGenericCall');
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
    p('fixture.dart:667:7 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:678:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:685:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__generic_closure() {
  p('fixture.dart:694:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:701:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:705:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:718:5 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:733:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:741:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:749:5 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:765:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:773:6 ctrl_1__iface_generic');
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
    p('fixture.dart:786:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:789:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      var x = a;
      x = b;
      return x;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:803:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:811:5 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__closure_call() {
  p('fixture.dart:821:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:824:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:834:5 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__closure_generic() {
  p('fixture.dart:845:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:848:17 func-lit');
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
    p('fixture.dart:863:7 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:874:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:877:17 func-lit');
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
    p('fixture.dart:891:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:894:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      var x = a;
      x = b;
      return x;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:908:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:920:8 CtxBoxCClosureFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    this.f = x;
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:931:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:934:17 func-lit');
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
    p('fixture.dart:951:7 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:965:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:974:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:986:8 CtxBoxCIfaceFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    this.f = x;
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:1002:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1012:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1020:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1023:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1026:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      var x = a;
      x = b;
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
    p('fixture.dart:1047:7 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1063:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1072:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1080:5 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1091:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1098:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_eq_right__call_generic': flow_eq_right__call_generic, 'flow_eq_right__call_iface': flow_eq_right__call_iface, 'flow_eq_right__call_closure': flow_eq_right__call_closure, 'flow_eq_right__generic_call': flow_eq_right__generic_call, 'flow_eq_right__generic_iface': flow_eq_right__generic_iface, 'flow_eq_right__generic_closure': flow_eq_right__generic_closure, 'flow_eq_right__iface_call': flow_eq_right__iface_call, 'flow_eq_right__iface_generic': flow_eq_right__iface_generic, 'flow_eq_right__iface_closure': flow_eq_right__iface_closure, 'flow_eq_right__closure_call': flow_eq_right__closure_call, 'flow_eq_right__closure_generic': flow_eq_right__closure_generic, 'flow_eq_right__closure_iface': flow_eq_right__closure_iface, 'flow_eq_right__field_closure': flow_eq_right__field_closure, 'flow_eq_right__closure_field': flow_eq_right__closure_field, 'flow_eq_right__field_iface': flow_eq_right__field_iface, 'flow_eq_right__iface_field': flow_eq_right__iface_field, 'flow_eq_right__closure_closure': flow_eq_right__closure_closure, 'flow_eq_right__iface_iface': flow_eq_right__iface_iface, 'flow_eq_right__generic_generic': flow_eq_right__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
