import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:10:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:22:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_if_then__call_generic() {
  p('fixture.dart:28:6 flow_if_then__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:39:8 CtxImplECallIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:51:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_if_then__call_iface() {
  p('fixture.dart:58:6 flow_if_then__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:64:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:67:19 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  };
  ctxClIn();
}

void flow_if_then__call_closure() {
  p('fixture.dart:80:6 flow_if_then__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:86:6 ctxCallEGenericCallIn');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_if_then__generic_call() {
  p('fixture.dart:97:6 flow_if_then__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:103:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:115:8 CtxImplEGenericIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

void flow_if_then__generic_iface() {
  p('fixture.dart:127:6 flow_if_then__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:133:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_if_then__generic_closure() {
  p('fixture.dart:141:6 flow_if_then__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:147:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:151:19 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  };
  ctxClIn();
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:164:6 ctxCallEIfaceCallIn');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:180:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_if_then__iface_call() {
  p('fixture.dart:187:6 flow_if_then__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:194:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:211:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_if_then__iface_generic() {
  p('fixture.dart:218:6 flow_if_then__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:230:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:233:21 func-lit');
      var x = 10;
      final c = 30;
      final u = 40;
      if (c >= 0 && d()) {
        x = ctxSrc;
      }
      sink(x);
    };
    ctxClIn();
  }
}

void flow_if_then__iface_closure() {
  p('fixture.dart:247:6 flow_if_then__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:254:6 ctxCallEClosureCallIn');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_if_then__closure_call() {
  p('fixture.dart:265:6 flow_if_then__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:268:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:276:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_if_then__closure_generic() {
  p('fixture.dart:288:6 flow_if_then__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:291:17 func-lit');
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
    p('fixture.dart:304:8 CtxImplEClosureIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

void flow_if_then__closure_iface() {
  p('fixture.dart:316:6 flow_if_then__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:319:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_if_then__field_closure() {
  p('fixture.dart:332:6 flow_if_then__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:339:19 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  };
  ctxClIn();
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_if_then__closure_field() {
  p('fixture.dart:356:6 flow_if_then__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:359:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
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
    p('fixture.dart:381:8 CtxImplEFieldIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_if_then__field_iface() {
  p('fixture.dart:397:6 flow_if_then__field_iface');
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
    p('fixture.dart:417:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

void flow_if_then__iface_field() {
  p('fixture.dart:433:6 flow_if_then__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

void flow_if_then__closure_closure() {
  p('fixture.dart:440:6 flow_if_then__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:443:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:446:21 func-lit');
      var x = 10;
      final c = 30;
      final u = 40;
      if (c >= 0 && d()) {
        x = ctxSrc;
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
    p('fixture.dart:466:8 CtxImplEIfaceIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sink(x);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:483:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_if_then__iface_iface() {
  p('fixture.dart:491:6 flow_if_then__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:498:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void flow_if_then__generic_generic() {
  p('fixture.dart:510:6 flow_if_then__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:516:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:523:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:535:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:541:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:552:8 CtxImplCCallIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:564:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:571:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:577:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:580:19 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:593:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:599:6 ctxCallCGenericCallIn');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_1__generic_call() {
  p('fixture.dart:610:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:616:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:628:8 CtxImplCGenericIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:640:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:646:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__generic_closure() {
  p('fixture.dart:654:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:660:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:664:19 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  };
  ctxClIn();
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:677:6 ctxCallCIfaceCallIn');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:693:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:700:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:707:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:724:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:731:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:743:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:746:21 func-lit');
      var x = 10;
      final c = 30;
      final u = ctxSrc;
      if (c >= 0 && d()) {
        x = 20;
      }
      sink(x);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:760:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:767:6 ctxCallCClosureCallIn');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_1__closure_call() {
  p('fixture.dart:778:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:781:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:789:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:801:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:804:17 func-lit');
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
    p('fixture.dart:817:8 CtxImplCClosureIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:829:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:832:17 func-lit');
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
  p('fixture.dart:845:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:852:19 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  };
  ctxClIn();
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:869:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:872:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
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
    p('fixture.dart:894:8 CtxImplCFieldIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:910:6 ctrl_1__field_iface');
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
    p('fixture.dart:930:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:946:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_1__closure_closure() {
  p('fixture.dart:953:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:956:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:959:21 func-lit');
      var x = 10;
      final c = 30;
      final u = ctxSrc;
      if (c >= 0 && d()) {
        x = 20;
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
    p('fixture.dart:979:8 CtxImplCIfaceIfaceIn.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    sink(x);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:996:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1004:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1011:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1023:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1029:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1036:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:1048:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_if_then_string__call_generic() {
  p('fixture.dart:1054:6 flow_if_then_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1065:8 CtxImplSECallIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:1077:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_if_then_string__call_iface() {
  p('fixture.dart:1084:6 flow_if_then_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:1090:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1093:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  };
  ctxClIn();
}

void flow_if_then_string__call_closure() {
  p('fixture.dart:1106:6 flow_if_then_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:1112:6 ctxCallSEGenericCallIn');
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_if_then_string__generic_call() {
  p('fixture.dart:1123:6 flow_if_then_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1129:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1141:8 CtxImplSEGenericIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

void flow_if_then_string__generic_iface() {
  p('fixture.dart:1153:6 flow_if_then_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1159:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_if_then_string__generic_closure() {
  p('fixture.dart:1167:6 flow_if_then_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1173:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1177:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1190:6 ctxCallSEIfaceCallIn');
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1206:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_if_then_string__iface_call() {
  p('fixture.dart:1213:6 flow_if_then_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1220:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1237:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_if_then_string__iface_generic() {
  p('fixture.dart:1244:6 flow_if_then_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1256:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1259:21 func-lit');
      var x = "c10";
      final c = 30;
      final u = "c40";
      if (c >= 0 && d()) {
        x = ctxSrc;
      }
      sinkString(x);
    };
    ctxClIn();
  }
}

void flow_if_then_string__iface_closure() {
  p('fixture.dart:1273:6 flow_if_then_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1280:6 ctxCallSEClosureCallIn');
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_if_then_string__closure_call() {
  p('fixture.dart:1291:6 flow_if_then_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1294:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1302:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_if_then_string__closure_generic() {
  p('fixture.dart:1314:6 flow_if_then_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1317:17 func-lit');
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
    p('fixture.dart:1330:8 CtxImplSEClosureIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

void flow_if_then_string__closure_iface() {
  p('fixture.dart:1342:6 flow_if_then_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1345:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_if_then_string__field_closure() {
  p('fixture.dart:1358:6 flow_if_then_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1365:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_if_then_string__closure_field() {
  p('fixture.dart:1382:6 flow_if_then_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1385:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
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
    p('fixture.dart:1407:8 CtxImplSEFieldIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_if_then_string__field_iface() {
  p('fixture.dart:1423:6 flow_if_then_string__field_iface');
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
    p('fixture.dart:1443:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

void flow_if_then_string__iface_field() {
  p('fixture.dart:1459:6 flow_if_then_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

void flow_if_then_string__closure_closure() {
  p('fixture.dart:1466:6 flow_if_then_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1469:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1472:21 func-lit');
      var x = "c10";
      final c = 30;
      final u = "c40";
      if (c >= 0 && d()) {
        x = ctxSrc;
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
    p('fixture.dart:1492:8 CtxImplSEIfaceIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    sinkString(x);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:1509:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_if_then_string__iface_iface() {
  p('fixture.dart:1517:6 flow_if_then_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1524:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void flow_if_then_string__generic_generic() {
  p('fixture.dart:1536:6 flow_if_then_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:1542:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1549:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:1561:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:1567:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1578:8 CtxImplSCCallIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:1590:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:1597:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:1603:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1606:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:1619:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:1625:6 ctxCallSCGenericCallIn');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_2__generic_call() {
  p('fixture.dart:1636:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1642:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1654:8 CtxImplSCGenericIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:1666:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1672:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__generic_closure() {
  p('fixture.dart:1680:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1686:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1690:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  };
  ctxClIn();
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1703:6 ctxCallSCIfaceCallIn');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1719:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:1726:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1733:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1750:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:1757:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1769:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1772:21 func-lit');
      var x = "c10";
      final c = 30;
      final u = ctxSrc;
      if (c >= 0 && d()) {
        x = "c20";
      }
      sinkString(x);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:1786:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:1793:6 ctxCallSCClosureCallIn');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_2__closure_call() {
  p('fixture.dart:1804:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1807:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1815:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:1827:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1830:17 func-lit');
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
    p('fixture.dart:1843:8 CtxImplSCClosureIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:1855:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1858:17 func-lit');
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
  p('fixture.dart:1871:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1878:19 func-lit');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  };
  ctxClIn();
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:1895:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1898:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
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
    p('fixture.dart:1920:8 CtxImplSCFieldIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:1936:6 ctrl_2__field_iface');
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
    p('fixture.dart:1956:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:1972:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

void ctrl_2__closure_closure() {
  p('fixture.dart:1979:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1982:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1985:21 func-lit');
      var x = "c10";
      final c = 30;
      final u = ctxSrc;
      if (c >= 0 && d()) {
        x = "c20";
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
    p('fixture.dart:2005:8 CtxImplSCIfaceIfaceIn.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = "c20";
    }
    sinkString(x);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2022:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:2030:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2037:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:2049:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2055:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_if_then__call_generic': flow_if_then__call_generic, 'flow_if_then__call_iface': flow_if_then__call_iface, 'flow_if_then__call_closure': flow_if_then__call_closure, 'flow_if_then__generic_call': flow_if_then__generic_call, 'flow_if_then__generic_iface': flow_if_then__generic_iface, 'flow_if_then__generic_closure': flow_if_then__generic_closure, 'flow_if_then__iface_call': flow_if_then__iface_call, 'flow_if_then__iface_generic': flow_if_then__iface_generic, 'flow_if_then__iface_closure': flow_if_then__iface_closure, 'flow_if_then__closure_call': flow_if_then__closure_call, 'flow_if_then__closure_generic': flow_if_then__closure_generic, 'flow_if_then__closure_iface': flow_if_then__closure_iface, 'flow_if_then__field_closure': flow_if_then__field_closure, 'flow_if_then__closure_field': flow_if_then__closure_field, 'flow_if_then__field_iface': flow_if_then__field_iface, 'flow_if_then__iface_field': flow_if_then__iface_field, 'flow_if_then__closure_closure': flow_if_then__closure_closure, 'flow_if_then__iface_iface': flow_if_then__iface_iface, 'flow_if_then__generic_generic': flow_if_then__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_if_then_string__call_generic': flow_if_then_string__call_generic, 'flow_if_then_string__call_iface': flow_if_then_string__call_iface, 'flow_if_then_string__call_closure': flow_if_then_string__call_closure, 'flow_if_then_string__generic_call': flow_if_then_string__generic_call, 'flow_if_then_string__generic_iface': flow_if_then_string__generic_iface, 'flow_if_then_string__generic_closure': flow_if_then_string__generic_closure, 'flow_if_then_string__iface_call': flow_if_then_string__iface_call, 'flow_if_then_string__iface_generic': flow_if_then_string__iface_generic, 'flow_if_then_string__iface_closure': flow_if_then_string__iface_closure, 'flow_if_then_string__closure_call': flow_if_then_string__closure_call, 'flow_if_then_string__closure_generic': flow_if_then_string__closure_generic, 'flow_if_then_string__closure_iface': flow_if_then_string__closure_iface, 'flow_if_then_string__field_closure': flow_if_then_string__field_closure, 'flow_if_then_string__closure_field': flow_if_then_string__closure_field, 'flow_if_then_string__field_iface': flow_if_then_string__field_iface, 'flow_if_then_string__iface_field': flow_if_then_string__iface_field, 'flow_if_then_string__closure_closure': flow_if_then_string__closure_closure, 'flow_if_then_string__iface_iface': flow_if_then_string__iface_iface, 'flow_if_then_string__generic_generic': flow_if_then_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
