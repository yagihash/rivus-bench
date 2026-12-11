import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__call_generic {
  final int _v;
  Gxflow_getter_field__call_generic(this._v);
  int get v {
    p('fixture.dart:13:11 Gxflow_getter_field__call_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:17:11 Gxflow_getter_field__call_generic.w');
    return _v + _v;
  }
}

void ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:23:6 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call_generic(a).v;
  final y = Gxflow_getter_field__call_generic(b).w;
  sink(x + y);
}

void ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:34:6 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenECallGenericIn(ctxSIn);
}

void flow_getter_field__call_generic() {
  p('fixture.dart:40:6 flow_getter_field__call_generic');
  final ctxS = source();
  ctxCallECallGeneric(ctxS);
}

class Gxflow_getter_field__call_iface {
  final int _v;
  Gxflow_getter_field__call_iface(this._v);
  int get v {
    p('fixture.dart:49:11 Gxflow_getter_field__call_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:53:11 Gxflow_getter_field__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerECallIfaceIn {
  void run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:64:8 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__call_iface(a).v;
    final y = Gxflow_getter_field__call_iface(b).w;
    sink(x + y);
  }
}

void ctxCallECallIface(int ctxArg) {
  p('fixture.dart:75:6 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_getter_field__call_iface() {
  p('fixture.dart:82:6 flow_getter_field__call_iface');
  final ctxS = source();
  ctxCallECallIface(ctxS);
}

class Gxflow_getter_field__call_closure {
  final int _v;
  Gxflow_getter_field__call_closure(this._v);
  int get v {
    p('fixture.dart:91:11 Gxflow_getter_field__call_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:95:11 Gxflow_getter_field__call_closure.w');
    return _v + _v;
  }
}

void ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:101:6 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:104:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__call_closure(a).v;
    final y = Gxflow_getter_field__call_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

void flow_getter_field__call_closure() {
  p('fixture.dart:116:6 flow_getter_field__call_closure');
  final ctxS = source();
  ctxCallECallClosure(ctxS);
}

class Gxflow_getter_field__generic_call {
  final int _v;
  Gxflow_getter_field__generic_call(this._v);
  int get v {
    p('fixture.dart:125:11 Gxflow_getter_field__generic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:129:11 Gxflow_getter_field__generic_call.w');
    return _v + _v;
  }
}

void ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic_call(a).v;
  final y = Gxflow_getter_field__generic_call(b).w;
  sink(x + y);
}

void flow_getter_field__generic_call() {
  p('fixture.dart:145:6 flow_getter_field__generic_call');
  final ctxS = source();
  ctxGenEGenericCall(ctxS);
}

void ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:151:6 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallEGenericCallIn(ctxSIn);
}

class Gxflow_getter_field__generic_iface {
  final int _v;
  Gxflow_getter_field__generic_iface(this._v);
  int get v {
    p('fixture.dart:161:11 Gxflow_getter_field__generic_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:165:11 Gxflow_getter_field__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  void run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:176:8 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__generic_iface(a).v;
    final y = Gxflow_getter_field__generic_iface(b).w;
    sink(x + y);
  }
}

void flow_getter_field__generic_iface() {
  p('fixture.dart:187:6 flow_getter_field__generic_iface');
  final ctxS = source();
  ctxGenEGenericIface(ctxS);
}

void ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:193:6 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxflow_getter_field__generic_closure {
  final int _v;
  Gxflow_getter_field__generic_closure(this._v);
  int get v {
    p('fixture.dart:204:11 Gxflow_getter_field__generic_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:208:11 Gxflow_getter_field__generic_closure.w');
    return _v + _v;
  }
}

void flow_getter_field__generic_closure() {
  p('fixture.dart:214:6 flow_getter_field__generic_closure');
  final ctxS = source();
  ctxGenEGenericClosure(ctxS);
}

void ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:220:6 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:224:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__generic_closure(a).v;
    final y = Gxflow_getter_field__generic_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

class Gxflow_getter_field__iface_call {
  final int _v;
  Gxflow_getter_field__iface_call(this._v);
  int get v {
    p('fixture.dart:239:11 Gxflow_getter_field__iface_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:243:11 Gxflow_getter_field__iface_call.w');
    return _v + _v;
  }
}

void ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:249:6 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__iface_call(a).v;
  final y = Gxflow_getter_field__iface_call(b).w;
  sink(x + y);
}

abstract class CtxRunnerEIfaceCall {
  void run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:264:8 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallEIfaceCallIn(ctxSIn);
  }
}

void flow_getter_field__iface_call() {
  p('fixture.dart:271:6 flow_getter_field__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__iface_generic {
  final int _v;
  Gxflow_getter_field__iface_generic(this._v);
  int get v {
    p('fixture.dart:281:11 Gxflow_getter_field__iface_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:285:11 Gxflow_getter_field__iface_generic.w');
    return _v + _v;
  }
}

void ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:291:6 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__iface_generic(a).v;
  final y = Gxflow_getter_field__iface_generic(b).w;
  sink(x + y);
}

abstract class CtxRunnerEIfaceGeneric {
  void run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:307:8 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenEIfaceGenericIn(ctxSIn);
  }
}

void flow_getter_field__iface_generic() {
  p('fixture.dart:314:6 flow_getter_field__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__iface_closure {
  final int _v;
  Gxflow_getter_field__iface_closure(this._v);
  int get v {
    p('fixture.dart:324:11 Gxflow_getter_field__iface_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:328:11 Gxflow_getter_field__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEIfaceClosure {
  void run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:339:8 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:342:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final x = Gxflow_getter_field__iface_closure(a).v;
      final y = Gxflow_getter_field__iface_closure(b).w;
      sink(x + y);
    };
    ctxClIn();
  }
}

void flow_getter_field__iface_closure() {
  p('fixture.dart:355:6 flow_getter_field__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__closure_call {
  final int _v;
  Gxflow_getter_field__closure_call(this._v);
  int get v {
    p('fixture.dart:365:11 Gxflow_getter_field__closure_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:369:11 Gxflow_getter_field__closure_call.w');
    return _v + _v;
  }
}

void ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:375:6 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__closure_call(a).v;
  final y = Gxflow_getter_field__closure_call(b).w;
  sink(x + y);
}

void flow_getter_field__closure_call() {
  p('fixture.dart:385:6 flow_getter_field__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:388:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field__closure_generic {
  final int _v;
  Gxflow_getter_field__closure_generic(this._v);
  int get v {
    p('fixture.dart:399:11 Gxflow_getter_field__closure_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:403:11 Gxflow_getter_field__closure_generic.w');
    return _v + _v;
  }
}

void ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:409:6 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__closure_generic(a).v;
  final y = Gxflow_getter_field__closure_generic(b).w;
  sink(x + y);
}

void flow_getter_field__closure_generic() {
  p('fixture.dart:420:6 flow_getter_field__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:423:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field__closure_iface {
  final int _v;
  Gxflow_getter_field__closure_iface(this._v);
  int get v {
    p('fixture.dart:434:11 Gxflow_getter_field__closure_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:438:11 Gxflow_getter_field__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  void run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:449:8 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure_iface(a).v;
    final y = Gxflow_getter_field__closure_iface(b).w;
    sink(x + y);
  }
}

void flow_getter_field__closure_iface() {
  p('fixture.dart:460:6 flow_getter_field__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:463:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field__field_closure {
  final int _v;
  Gxflow_getter_field__field_closure(this._v);
  int get v {
    p('fixture.dart:475:11 Gxflow_getter_field__field_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:479:11 Gxflow_getter_field__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;
}

void flow_getter_field__field_closure() {
  p('fixture.dart:489:6 flow_getter_field__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:496:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__field_closure(a).v;
    final y = Gxflow_getter_field__field_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

class Gxflow_getter_field__closure_field {
  final int _v;
  Gxflow_getter_field__closure_field(this._v);
  int get v {
    p('fixture.dart:511:11 Gxflow_getter_field__closure_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:515:11 Gxflow_getter_field__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;
}

void flow_getter_field__closure_field() {
  p('fixture.dart:525:6 flow_getter_field__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:528:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure_field(a).v;
    final y = Gxflow_getter_field__closure_field(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxflow_getter_field__field_iface {
  final int _v;
  Gxflow_getter_field__field_iface(this._v);
  int get v {
    p('fixture.dart:547:11 Gxflow_getter_field__field_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:551:11 Gxflow_getter_field__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  void run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:562:8 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__field_iface(a).v;
    final y = Gxflow_getter_field__field_iface(b).w;
    sink(x + y);
  }
}

class CtxBoxEFieldIface {
  int f = 0;
}

void flow_getter_field__field_iface() {
  p('fixture.dart:577:6 flow_getter_field__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxflow_getter_field__iface_field {
  final int _v;
  Gxflow_getter_field__iface_field(this._v);
  int get v {
    p('fixture.dart:591:11 Gxflow_getter_field__iface_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:595:11 Gxflow_getter_field__iface_field.w');
    return _v + _v;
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
    p('fixture.dart:610:8 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface_field(a).v;
    final y = Gxflow_getter_field__iface_field(b).w;
    sink(x + y);
  }
}

void flow_getter_field__iface_field() {
  p('fixture.dart:625:6 flow_getter_field__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__closure_closure {
  final int _v;
  Gxflow_getter_field__closure_closure(this._v);
  int get v {
    p('fixture.dart:635:11 Gxflow_getter_field__closure_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:639:11 Gxflow_getter_field__closure_closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure_closure() {
  p('fixture.dart:645:6 flow_getter_field__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:648:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:651:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final x = Gxflow_getter_field__closure_closure(a).v;
      final y = Gxflow_getter_field__closure_closure(b).w;
      sink(x + y);
    };
    ctxClIn();
  };
  ctxCl();
}

class Gxflow_getter_field__iface_iface {
  final int _v;
  Gxflow_getter_field__iface_iface(this._v);
  int get v {
    p('fixture.dart:668:11 Gxflow_getter_field__iface_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:672:11 Gxflow_getter_field__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  void run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:683:8 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface_iface(a).v;
    final y = Gxflow_getter_field__iface_iface(b).w;
    sink(x + y);
  }
}

abstract class CtxRunnerEIfaceIface {
  void run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:699:8 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_getter_field__iface_iface() {
  p('fixture.dart:707:6 flow_getter_field__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__generic_generic {
  final int _v;
  Gxflow_getter_field__generic_generic(this._v);
  int get v {
    p('fixture.dart:717:11 Gxflow_getter_field__generic_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:721:11 Gxflow_getter_field__generic_generic.w');
    return _v + _v;
  }
}

void ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:727:6 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic_generic(a).v;
  final y = Gxflow_getter_field__generic_generic(b).w;
  sink(x + y);
}

void flow_getter_field__generic_generic() {
  p('fixture.dart:738:6 flow_getter_field__generic_generic');
  final ctxS = source();
  ctxGenEGenericGeneric(ctxS);
}

void ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:744:6 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenEGenericGenericIn(ctxSIn);
}

class Gxctrl_1__call_generic {
  final int _v;
  Gxctrl_1__call_generic(this._v);
  int get v {
    p('fixture.dart:754:11 Gxctrl_1__call_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:758:11 Gxctrl_1__call_generic.w');
    return _v + _v;
  }
}

void ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:764:6 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call_generic(a).v;
  final y = Gxctrl_1__call_generic(b).w;
  sink(x + y);
}

void ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:775:6 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenCCallGenericIn(ctxSIn);
}

void ctrl_1__call_generic() {
  p('fixture.dart:781:6 ctrl_1__call_generic');
  final ctxS = source();
  ctxCallCCallGeneric(ctxS);
}

class Gxctrl_1__call_iface {
  final int _v;
  Gxctrl_1__call_iface(this._v);
  int get v {
    p('fixture.dart:790:11 Gxctrl_1__call_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:794:11 Gxctrl_1__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  void run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:805:8 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__call_iface(a).v;
    final y = Gxctrl_1__call_iface(b).w;
    sink(x + y);
  }
}

void ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:816:6 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_1__call_iface() {
  p('fixture.dart:823:6 ctrl_1__call_iface');
  final ctxS = source();
  ctxCallCCallIface(ctxS);
}

class Gxctrl_1__call_closure {
  final int _v;
  Gxctrl_1__call_closure(this._v);
  int get v {
    p('fixture.dart:832:11 Gxctrl_1__call_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:836:11 Gxctrl_1__call_closure.w');
    return _v + _v;
  }
}

void ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:842:6 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:845:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__call_closure(a).v;
    final y = Gxctrl_1__call_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

void ctrl_1__call_closure() {
  p('fixture.dart:857:6 ctrl_1__call_closure');
  final ctxS = source();
  ctxCallCCallClosure(ctxS);
}

class Gxctrl_1__generic_call {
  final int _v;
  Gxctrl_1__generic_call(this._v);
  int get v {
    p('fixture.dart:866:11 Gxctrl_1__generic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:870:11 Gxctrl_1__generic_call.w');
    return _v + _v;
  }
}

void ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:876:6 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic_call(a).v;
  final y = Gxctrl_1__generic_call(b).w;
  sink(x + y);
}

void ctrl_1__generic_call() {
  p('fixture.dart:886:6 ctrl_1__generic_call');
  final ctxS = source();
  ctxGenCGenericCall(ctxS);
}

void ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:892:6 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallCGenericCallIn(ctxSIn);
}

class Gxctrl_1__generic_iface {
  final int _v;
  Gxctrl_1__generic_iface(this._v);
  int get v {
    p('fixture.dart:902:11 Gxctrl_1__generic_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:906:11 Gxctrl_1__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  void run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:917:8 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__generic_iface(a).v;
    final y = Gxctrl_1__generic_iface(b).w;
    sink(x + y);
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:928:6 ctrl_1__generic_iface');
  final ctxS = source();
  ctxGenCGenericIface(ctxS);
}

void ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:934:6 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxctrl_1__generic_closure {
  final int _v;
  Gxctrl_1__generic_closure(this._v);
  int get v {
    p('fixture.dart:945:11 Gxctrl_1__generic_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:949:11 Gxctrl_1__generic_closure.w');
    return _v + _v;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:955:6 ctrl_1__generic_closure');
  final ctxS = source();
  ctxGenCGenericClosure(ctxS);
}

void ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:961:6 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:965:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__generic_closure(a).v;
    final y = Gxctrl_1__generic_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

class Gxctrl_1__iface_call {
  final int _v;
  Gxctrl_1__iface_call(this._v);
  int get v {
    p('fixture.dart:980:11 Gxctrl_1__iface_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:984:11 Gxctrl_1__iface_call.w');
    return _v + _v;
  }
}

void ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:990:6 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__iface_call(a).v;
  final y = Gxctrl_1__iface_call(b).w;
  sink(x + y);
}

abstract class CtxRunnerCIfaceCall {
  void run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  void run(int ctxArg) {
    p('fixture.dart:1005:8 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallCIfaceCallIn(ctxSIn);
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:1012:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  ctxR.run(ctxS);
}

class Gxctrl_1__iface_generic {
  final int _v;
  Gxctrl_1__iface_generic(this._v);
  int get v {
    p('fixture.dart:1022:11 Gxctrl_1__iface_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1026:11 Gxctrl_1__iface_generic.w');
    return _v + _v;
  }
}

void ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1032:6 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__iface_generic(a).v;
  final y = Gxctrl_1__iface_generic(b).w;
  sink(x + y);
}

abstract class CtxRunnerCIfaceGeneric {
  void run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  void run(int ctxArg) {
    p('fixture.dart:1048:8 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1055:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  ctxR.run(ctxS);
}

class Gxctrl_1__iface_closure {
  final int _v;
  Gxctrl_1__iface_closure(this._v);
  int get v {
    p('fixture.dart:1065:11 Gxctrl_1__iface_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1069:11 Gxctrl_1__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCIfaceClosure {
  void run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  void run(int ctxArg) {
    p('fixture.dart:1080:8 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1083:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final x = Gxctrl_1__iface_closure(a).v;
      final y = Gxctrl_1__iface_closure(b).w;
      sink(x + y);
    };
    ctxClIn();
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1096:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  ctxR.run(ctxS);
}

class Gxctrl_1__closure_call {
  final int _v;
  Gxctrl_1__closure_call(this._v);
  int get v {
    p('fixture.dart:1106:11 Gxctrl_1__closure_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1110:11 Gxctrl_1__closure_call.w');
    return _v + _v;
  }
}

void ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1116:6 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__closure_call(a).v;
  final y = Gxctrl_1__closure_call(b).w;
  sink(x + y);
}

void ctrl_1__closure_call() {
  p('fixture.dart:1126:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1129:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_1__closure_generic {
  final int _v;
  Gxctrl_1__closure_generic(this._v);
  int get v {
    p('fixture.dart:1140:11 Gxctrl_1__closure_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1144:11 Gxctrl_1__closure_generic.w');
    return _v + _v;
  }
}

void ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1150:6 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__closure_generic(a).v;
  final y = Gxctrl_1__closure_generic(b).w;
  sink(x + y);
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1161:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1164:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_1__closure_iface {
  final int _v;
  Gxctrl_1__closure_iface(this._v);
  int get v {
    p('fixture.dart:1175:11 Gxctrl_1__closure_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1179:11 Gxctrl_1__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  void run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1190:8 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure_iface(a).v;
    final y = Gxctrl_1__closure_iface(b).w;
    sink(x + y);
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1201:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1204:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_1__field_closure {
  final int _v;
  Gxctrl_1__field_closure(this._v);
  int get v {
    p('fixture.dart:1216:11 Gxctrl_1__field_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1220:11 Gxctrl_1__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;
}

void ctrl_1__field_closure() {
  p('fixture.dart:1230:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1237:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__field_closure(a).v;
    final y = Gxctrl_1__field_closure(b).w;
    sink(x + y);
  };
  ctxClIn();
}

class Gxctrl_1__closure_field {
  final int _v;
  Gxctrl_1__closure_field(this._v);
  int get v {
    p('fixture.dart:1252:11 Gxctrl_1__closure_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1256:11 Gxctrl_1__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;
}

void ctrl_1__closure_field() {
  p('fixture.dart:1266:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1269:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure_field(a).v;
    final y = Gxctrl_1__closure_field(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxctrl_1__field_iface {
  final int _v;
  Gxctrl_1__field_iface(this._v);
  int get v {
    p('fixture.dart:1288:11 Gxctrl_1__field_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1292:11 Gxctrl_1__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  void run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1303:8 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__field_iface(a).v;
    final y = Gxctrl_1__field_iface(b).w;
    sink(x + y);
  }
}

class CtxBoxCFieldIface {
  int f = 0;
}

void ctrl_1__field_iface() {
  p('fixture.dart:1318:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxctrl_1__iface_field {
  final int _v;
  Gxctrl_1__iface_field(this._v);
  int get v {
    p('fixture.dart:1332:11 Gxctrl_1__iface_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1336:11 Gxctrl_1__iface_field.w');
    return _v + _v;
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
    p('fixture.dart:1351:8 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface_field(a).v;
    final y = Gxctrl_1__iface_field(b).w;
    sink(x + y);
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1366:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  ctxR.run(ctxS);
}

class Gxctrl_1__closure_closure {
  final int _v;
  Gxctrl_1__closure_closure(this._v);
  int get v {
    p('fixture.dart:1376:11 Gxctrl_1__closure_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1380:11 Gxctrl_1__closure_closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1386:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1389:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1392:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final x = Gxctrl_1__closure_closure(a).v;
      final y = Gxctrl_1__closure_closure(b).w;
      sink(x + y);
    };
    ctxClIn();
  };
  ctxCl();
}

class Gxctrl_1__iface_iface {
  final int _v;
  Gxctrl_1__iface_iface(this._v);
  int get v {
    p('fixture.dart:1409:11 Gxctrl_1__iface_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1413:11 Gxctrl_1__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  void run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  void run(int ctxSrc) {
    p('fixture.dart:1424:8 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface_iface(a).v;
    final y = Gxctrl_1__iface_iface(b).w;
    sink(x + y);
  }
}

abstract class CtxRunnerCIfaceIface {
  void run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  void run(int ctxArg) {
    p('fixture.dart:1440:8 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1448:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  ctxR.run(ctxS);
}

class Gxctrl_1__generic_generic {
  final int _v;
  Gxctrl_1__generic_generic(this._v);
  int get v {
    p('fixture.dart:1458:11 Gxctrl_1__generic_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1462:11 Gxctrl_1__generic_generic.w');
    return _v + _v;
  }
}

void ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1468:6 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic_generic(a).v;
  final y = Gxctrl_1__generic_generic(b).w;
  sink(x + y);
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1479:6 ctrl_1__generic_generic');
  final ctxS = source();
  ctxGenCGenericGeneric(ctxS);
}

void ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1485:6 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenCGenericGenericIn(ctxSIn);
}

class Gxflow_getter_field_string__call_generic {
  final String _v;
  Gxflow_getter_field_string__call_generic(this._v);
  String get v {
    p('fixture.dart:1495:14 Gxflow_getter_field_string__call_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1499:14 Gxflow_getter_field_string__call_generic.w');
    return _v + _v;
  }
}

void ctxGenSECallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1505:6 ctxGenSECallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__call_generic(a).v;
  final y = Gxflow_getter_field_string__call_generic(b).w;
  sinkString(x + y);
}

void ctxCallSECallGeneric(String ctxArg) {
  p('fixture.dart:1516:6 ctxCallSECallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSECallGenericIn(ctxSIn);
}

void flow_getter_field_string__call_generic() {
  p('fixture.dart:1522:6 flow_getter_field_string__call_generic');
  final ctxS = sourceString();
  ctxCallSECallGeneric(ctxS);
}

class Gxflow_getter_field_string__call_iface {
  final String _v;
  Gxflow_getter_field_string__call_iface(this._v);
  String get v {
    p('fixture.dart:1531:14 Gxflow_getter_field_string__call_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1535:14 Gxflow_getter_field_string__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSECallIfaceIn {
  void run(String src);
}

class CtxImplSECallIfaceIn implements CtxRunnerSECallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1546:8 CtxImplSECallIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__call_iface(a).v;
    final y = Gxflow_getter_field_string__call_iface(b).w;
    sinkString(x + y);
  }
}

void ctxCallSECallIface(String ctxArg) {
  p('fixture.dart:1557:6 ctxCallSECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSECallIfaceIn ctxRIn = CtxImplSECallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void flow_getter_field_string__call_iface() {
  p('fixture.dart:1564:6 flow_getter_field_string__call_iface');
  final ctxS = sourceString();
  ctxCallSECallIface(ctxS);
}

class Gxflow_getter_field_string__call_closure {
  final String _v;
  Gxflow_getter_field_string__call_closure(this._v);
  String get v {
    p('fixture.dart:1573:14 Gxflow_getter_field_string__call_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1577:14 Gxflow_getter_field_string__call_closure.w');
    return _v + _v;
  }
}

void ctxCallSECallClosure(String ctxArg) {
  p('fixture.dart:1583:6 ctxCallSECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1586:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__call_closure(a).v;
    final y = Gxflow_getter_field_string__call_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

void flow_getter_field_string__call_closure() {
  p('fixture.dart:1598:6 flow_getter_field_string__call_closure');
  final ctxS = sourceString();
  ctxCallSECallClosure(ctxS);
}

class Gxflow_getter_field_string__generic_call {
  final String _v;
  Gxflow_getter_field_string__generic_call(this._v);
  String get v {
    p('fixture.dart:1607:14 Gxflow_getter_field_string__generic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1611:14 Gxflow_getter_field_string__generic_call.w');
    return _v + _v;
  }
}

void ctxCallSEGenericCallIn(String ctxSrc) {
  p('fixture.dart:1617:6 ctxCallSEGenericCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__generic_call(a).v;
  final y = Gxflow_getter_field_string__generic_call(b).w;
  sinkString(x + y);
}

void flow_getter_field_string__generic_call() {
  p('fixture.dart:1627:6 flow_getter_field_string__generic_call');
  final ctxS = sourceString();
  ctxGenSEGenericCall(ctxS);
}

void ctxGenSEGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:1633:6 ctxGenSEGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSEGenericCallIn(ctxSIn);
}

class Gxflow_getter_field_string__generic_iface {
  final String _v;
  Gxflow_getter_field_string__generic_iface(this._v);
  String get v {
    p('fixture.dart:1643:14 Gxflow_getter_field_string__generic_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1647:14 Gxflow_getter_field_string__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSEGenericIfaceIn {
  void run(String src);
}

class CtxImplSEGenericIfaceIn implements CtxRunnerSEGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1658:8 CtxImplSEGenericIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__generic_iface(a).v;
    final y = Gxflow_getter_field_string__generic_iface(b).w;
    sinkString(x + y);
  }
}

void flow_getter_field_string__generic_iface() {
  p('fixture.dart:1669:6 flow_getter_field_string__generic_iface');
  final ctxS = sourceString();
  ctxGenSEGenericIface(ctxS);
}

void ctxGenSEGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:1675:6 ctxGenSEGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSEGenericIfaceIn ctxRIn = CtxImplSEGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxflow_getter_field_string__generic_closure {
  final String _v;
  Gxflow_getter_field_string__generic_closure(this._v);
  String get v {
    p('fixture.dart:1686:14 Gxflow_getter_field_string__generic_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1690:14 Gxflow_getter_field_string__generic_closure.w');
    return _v + _v;
  }
}

void flow_getter_field_string__generic_closure() {
  p('fixture.dart:1696:6 flow_getter_field_string__generic_closure');
  final ctxS = sourceString();
  ctxGenSEGenericClosure(ctxS);
}

void ctxGenSEGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:1702:6 ctxGenSEGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1706:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__generic_closure(a).v;
    final y = Gxflow_getter_field_string__generic_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

class Gxflow_getter_field_string__iface_call {
  final String _v;
  Gxflow_getter_field_string__iface_call(this._v);
  String get v {
    p('fixture.dart:1721:14 Gxflow_getter_field_string__iface_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1725:14 Gxflow_getter_field_string__iface_call.w');
    return _v + _v;
  }
}

void ctxCallSEIfaceCallIn(String ctxSrc) {
  p('fixture.dart:1731:6 ctxCallSEIfaceCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__iface_call(a).v;
  final y = Gxflow_getter_field_string__iface_call(b).w;
  sinkString(x + y);
}

abstract class CtxRunnerSEIfaceCall {
  void run(String src);
}

class CtxImplSEIfaceCall implements CtxRunnerSEIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:1746:8 CtxImplSEIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSEIfaceCallIn(ctxSIn);
  }
}

void flow_getter_field_string__iface_call() {
  p('fixture.dart:1753:6 flow_getter_field_string__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceCall ctxR = CtxImplSEIfaceCall();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__iface_generic {
  final String _v;
  Gxflow_getter_field_string__iface_generic(this._v);
  String get v {
    p('fixture.dart:1763:14 Gxflow_getter_field_string__iface_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1767:14 Gxflow_getter_field_string__iface_generic.w');
    return _v + _v;
  }
}

void ctxGenSEIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1773:6 ctxGenSEIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__iface_generic(a).v;
  final y = Gxflow_getter_field_string__iface_generic(b).w;
  sinkString(x + y);
}

abstract class CtxRunnerSEIfaceGeneric {
  void run(String src);
}

class CtxImplSEIfaceGeneric implements CtxRunnerSEIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:1789:8 CtxImplSEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSEIfaceGenericIn(ctxSIn);
  }
}

void flow_getter_field_string__iface_generic() {
  p('fixture.dart:1796:6 flow_getter_field_string__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceGeneric ctxR = CtxImplSEIfaceGeneric();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__iface_closure {
  final String _v;
  Gxflow_getter_field_string__iface_closure(this._v);
  String get v {
    p('fixture.dart:1806:14 Gxflow_getter_field_string__iface_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1810:14 Gxflow_getter_field_string__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSEIfaceClosure {
  void run(String src);
}

class CtxImplSEIfaceClosure implements CtxRunnerSEIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:1821:8 CtxImplSEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1824:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final x = Gxflow_getter_field_string__iface_closure(a).v;
      final y = Gxflow_getter_field_string__iface_closure(b).w;
      sinkString(x + y);
    };
    ctxClIn();
  }
}

void flow_getter_field_string__iface_closure() {
  p('fixture.dart:1837:6 flow_getter_field_string__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceClosure ctxR = CtxImplSEIfaceClosure();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__closure_call {
  final String _v;
  Gxflow_getter_field_string__closure_call(this._v);
  String get v {
    p('fixture.dart:1847:14 Gxflow_getter_field_string__closure_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1851:14 Gxflow_getter_field_string__closure_call.w');
    return _v + _v;
  }
}

void ctxCallSEClosureCallIn(String ctxSrc) {
  p('fixture.dart:1857:6 ctxCallSEClosureCallIn');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__closure_call(a).v;
  final y = Gxflow_getter_field_string__closure_call(b).w;
  sinkString(x + y);
}

void flow_getter_field_string__closure_call() {
  p('fixture.dart:1867:6 flow_getter_field_string__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1870:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSEClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field_string__closure_generic {
  final String _v;
  Gxflow_getter_field_string__closure_generic(this._v);
  String get v {
    p('fixture.dart:1881:14 Gxflow_getter_field_string__closure_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1885:14 Gxflow_getter_field_string__closure_generic.w');
    return _v + _v;
  }
}

void ctxGenSEClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:1891:6 ctxGenSEClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__closure_generic(a).v;
  final y = Gxflow_getter_field_string__closure_generic(b).w;
  sinkString(x + y);
}

void flow_getter_field_string__closure_generic() {
  p('fixture.dart:1902:6 flow_getter_field_string__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1905:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSEClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field_string__closure_iface {
  final String _v;
  Gxflow_getter_field_string__closure_iface(this._v);
  String get v {
    p('fixture.dart:1916:14 Gxflow_getter_field_string__closure_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1920:14 Gxflow_getter_field_string__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSEClosureIfaceIn {
  void run(String src);
}

class CtxImplSEClosureIfaceIn implements CtxRunnerSEClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:1931:8 CtxImplSEClosureIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__closure_iface(a).v;
    final y = Gxflow_getter_field_string__closure_iface(b).w;
    sinkString(x + y);
  }
}

void flow_getter_field_string__closure_iface() {
  p('fixture.dart:1942:6 flow_getter_field_string__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:1945:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSEClosureIfaceIn ctxRIn = CtxImplSEClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Gxflow_getter_field_string__field_closure {
  final String _v;
  Gxflow_getter_field_string__field_closure(this._v);
  String get v {
    p('fixture.dart:1957:14 Gxflow_getter_field_string__field_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1961:14 Gxflow_getter_field_string__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxSEFieldClosure {
  String f = "";
}

void flow_getter_field_string__field_closure() {
  p('fixture.dart:1971:6 flow_getter_field_string__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1978:19 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__field_closure(a).v;
    final y = Gxflow_getter_field_string__field_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

class Gxflow_getter_field_string__closure_field {
  final String _v;
  Gxflow_getter_field_string__closure_field(this._v);
  String get v {
    p('fixture.dart:1993:14 Gxflow_getter_field_string__closure_field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1997:14 Gxflow_getter_field_string__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxSEClosureFieldIn {
  String f = "";
}

void flow_getter_field_string__closure_field() {
  p('fixture.dart:2007:6 flow_getter_field_string__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2010:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__closure_field(a).v;
    final y = Gxflow_getter_field_string__closure_field(b).w;
    sinkString(x + y);
  };
  ctxCl();
}

class Gxflow_getter_field_string__field_iface {
  final String _v;
  Gxflow_getter_field_string__field_iface(this._v);
  String get v {
    p('fixture.dart:2029:14 Gxflow_getter_field_string__field_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2033:14 Gxflow_getter_field_string__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSEFieldIfaceIn {
  void run(String src);
}

class CtxImplSEFieldIfaceIn implements CtxRunnerSEFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2044:8 CtxImplSEFieldIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__field_iface(a).v;
    final y = Gxflow_getter_field_string__field_iface(b).w;
    sinkString(x + y);
  }
}

class CtxBoxSEFieldIface {
  String f = "";
}

void flow_getter_field_string__field_iface() {
  p('fixture.dart:2059:6 flow_getter_field_string__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSEFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSEFieldIfaceIn ctxRIn = CtxImplSEFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxflow_getter_field_string__iface_field {
  final String _v;
  Gxflow_getter_field_string__iface_field(this._v);
  String get v {
    p('fixture.dart:2073:14 Gxflow_getter_field_string__iface_field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2077:14 Gxflow_getter_field_string__iface_field.w');
    return _v + _v;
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
    p('fixture.dart:2092:8 CtxImplSEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSEIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__iface_field(a).v;
    final y = Gxflow_getter_field_string__iface_field(b).w;
    sinkString(x + y);
  }
}

void flow_getter_field_string__iface_field() {
  p('fixture.dart:2107:6 flow_getter_field_string__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceField ctxR = CtxImplSEIfaceField();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__closure_closure {
  final String _v;
  Gxflow_getter_field_string__closure_closure(this._v);
  String get v {
    p('fixture.dart:2117:14 Gxflow_getter_field_string__closure_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2121:14 Gxflow_getter_field_string__closure_closure.w');
    return _v + _v;
  }
}

void flow_getter_field_string__closure_closure() {
  p('fixture.dart:2127:6 flow_getter_field_string__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2130:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2133:21 func-lit');
      final u = "c30";
      final a = ctxSrc;
      final b = "c20";
      final x = Gxflow_getter_field_string__closure_closure(a).v;
      final y = Gxflow_getter_field_string__closure_closure(b).w;
      sinkString(x + y);
    };
    ctxClIn();
  };
  ctxCl();
}

class Gxflow_getter_field_string__iface_iface {
  final String _v;
  Gxflow_getter_field_string__iface_iface(this._v);
  String get v {
    p('fixture.dart:2150:14 Gxflow_getter_field_string__iface_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2154:14 Gxflow_getter_field_string__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSEIfaceIfaceIn {
  void run(String src);
}

class CtxImplSEIfaceIfaceIn implements CtxRunnerSEIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2165:8 CtxImplSEIfaceIfaceIn.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__iface_iface(a).v;
    final y = Gxflow_getter_field_string__iface_iface(b).w;
    sinkString(x + y);
  }
}

abstract class CtxRunnerSEIfaceIface {
  void run(String src);
}

class CtxImplSEIfaceIface implements CtxRunnerSEIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2181:8 CtxImplSEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSEIfaceIfaceIn ctxRIn = CtxImplSEIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void flow_getter_field_string__iface_iface() {
  p('fixture.dart:2189:6 flow_getter_field_string__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSEIfaceIface ctxR = CtxImplSEIfaceIface();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__generic_generic {
  final String _v;
  Gxflow_getter_field_string__generic_generic(this._v);
  String get v {
    p('fixture.dart:2199:14 Gxflow_getter_field_string__generic_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2203:14 Gxflow_getter_field_string__generic_generic.w');
    return _v + _v;
  }
}

void ctxGenSEGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2209:6 ctxGenSEGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__generic_generic(a).v;
  final y = Gxflow_getter_field_string__generic_generic(b).w;
  sinkString(x + y);
}

void flow_getter_field_string__generic_generic() {
  p('fixture.dart:2220:6 flow_getter_field_string__generic_generic');
  final ctxS = sourceString();
  ctxGenSEGenericGeneric(ctxS);
}

void ctxGenSEGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2226:6 ctxGenSEGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSEGenericGenericIn(ctxSIn);
}

class Gxctrl_2__call_generic {
  final String _v;
  Gxctrl_2__call_generic(this._v);
  String get v {
    p('fixture.dart:2236:14 Gxctrl_2__call_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2240:14 Gxctrl_2__call_generic.w');
    return _v + _v;
  }
}

void ctxGenSCCallGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2246:6 ctxGenSCCallGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__call_generic(a).v;
  final y = Gxctrl_2__call_generic(b).w;
  sinkString(x + y);
}

void ctxCallSCCallGeneric(String ctxArg) {
  p('fixture.dart:2257:6 ctxCallSCCallGeneric');
  final ctxSIn = ctxArg;
  ctxGenSCCallGenericIn(ctxSIn);
}

void ctrl_2__call_generic() {
  p('fixture.dart:2263:6 ctrl_2__call_generic');
  final ctxS = sourceString();
  ctxCallSCCallGeneric(ctxS);
}

class Gxctrl_2__call_iface {
  final String _v;
  Gxctrl_2__call_iface(this._v);
  String get v {
    p('fixture.dart:2272:14 Gxctrl_2__call_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2276:14 Gxctrl_2__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCCallIfaceIn {
  void run(String src);
}

class CtxImplSCCallIfaceIn implements CtxRunnerSCCallIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2287:8 CtxImplSCCallIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__call_iface(a).v;
    final y = Gxctrl_2__call_iface(b).w;
    sinkString(x + y);
  }
}

void ctxCallSCCallIface(String ctxArg) {
  p('fixture.dart:2298:6 ctxCallSCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerSCCallIfaceIn ctxRIn = CtxImplSCCallIfaceIn();
  ctxRIn.run(ctxSIn);
}

void ctrl_2__call_iface() {
  p('fixture.dart:2305:6 ctrl_2__call_iface');
  final ctxS = sourceString();
  ctxCallSCCallIface(ctxS);
}

class Gxctrl_2__call_closure {
  final String _v;
  Gxctrl_2__call_closure(this._v);
  String get v {
    p('fixture.dart:2314:14 Gxctrl_2__call_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2318:14 Gxctrl_2__call_closure.w');
    return _v + _v;
  }
}

void ctxCallSCCallClosure(String ctxArg) {
  p('fixture.dart:2324:6 ctxCallSCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2327:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__call_closure(a).v;
    final y = Gxctrl_2__call_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

void ctrl_2__call_closure() {
  p('fixture.dart:2339:6 ctrl_2__call_closure');
  final ctxS = sourceString();
  ctxCallSCCallClosure(ctxS);
}

class Gxctrl_2__generic_call {
  final String _v;
  Gxctrl_2__generic_call(this._v);
  String get v {
    p('fixture.dart:2348:14 Gxctrl_2__generic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2352:14 Gxctrl_2__generic_call.w');
    return _v + _v;
  }
}

void ctxCallSCGenericCallIn(String ctxSrc) {
  p('fixture.dart:2358:6 ctxCallSCGenericCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__generic_call(a).v;
  final y = Gxctrl_2__generic_call(b).w;
  sinkString(x + y);
}

void ctrl_2__generic_call() {
  p('fixture.dart:2368:6 ctrl_2__generic_call');
  final ctxS = sourceString();
  ctxGenSCGenericCall(ctxS);
}

void ctxGenSCGenericCall<T extends String>(T ctxP) {
  p('fixture.dart:2374:6 ctxGenSCGenericCall');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxCallSCGenericCallIn(ctxSIn);
}

class Gxctrl_2__generic_iface {
  final String _v;
  Gxctrl_2__generic_iface(this._v);
  String get v {
    p('fixture.dart:2384:14 Gxctrl_2__generic_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2388:14 Gxctrl_2__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCGenericIfaceIn {
  void run(String src);
}

class CtxImplSCGenericIfaceIn implements CtxRunnerSCGenericIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2399:8 CtxImplSCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__generic_iface(a).v;
    final y = Gxctrl_2__generic_iface(b).w;
    sinkString(x + y);
  }
}

void ctrl_2__generic_iface() {
  p('fixture.dart:2410:6 ctrl_2__generic_iface');
  final ctxS = sourceString();
  ctxGenSCGenericIface(ctxS);
}

void ctxGenSCGenericIface<T extends String>(T ctxP) {
  p('fixture.dart:2416:6 ctxGenSCGenericIface');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerSCGenericIfaceIn ctxRIn = CtxImplSCGenericIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxctrl_2__generic_closure {
  final String _v;
  Gxctrl_2__generic_closure(this._v);
  String get v {
    p('fixture.dart:2427:14 Gxctrl_2__generic_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2431:14 Gxctrl_2__generic_closure.w');
    return _v + _v;
  }
}

void ctrl_2__generic_closure() {
  p('fixture.dart:2437:6 ctrl_2__generic_closure');
  final ctxS = sourceString();
  ctxGenSCGenericClosure(ctxS);
}

void ctxGenSCGenericClosure<T extends String>(T ctxP) {
  p('fixture.dart:2443:6 ctxGenSCGenericClosure');
  final String ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2447:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__generic_closure(a).v;
    final y = Gxctrl_2__generic_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

class Gxctrl_2__iface_call {
  final String _v;
  Gxctrl_2__iface_call(this._v);
  String get v {
    p('fixture.dart:2462:14 Gxctrl_2__iface_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2466:14 Gxctrl_2__iface_call.w');
    return _v + _v;
  }
}

void ctxCallSCIfaceCallIn(String ctxSrc) {
  p('fixture.dart:2472:6 ctxCallSCIfaceCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__iface_call(a).v;
  final y = Gxctrl_2__iface_call(b).w;
  sinkString(x + y);
}

abstract class CtxRunnerSCIfaceCall {
  void run(String src);
}

class CtxImplSCIfaceCall implements CtxRunnerSCIfaceCall {
  void run(String ctxArg) {
    p('fixture.dart:2487:8 CtxImplSCIfaceCall.run');
    final ctxSIn = ctxArg;
    ctxCallSCIfaceCallIn(ctxSIn);
  }
}

void ctrl_2__iface_call() {
  p('fixture.dart:2494:6 ctrl_2__iface_call');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceCall ctxR = CtxImplSCIfaceCall();
  ctxR.run(ctxS);
}

class Gxctrl_2__iface_generic {
  final String _v;
  Gxctrl_2__iface_generic(this._v);
  String get v {
    p('fixture.dart:2504:14 Gxctrl_2__iface_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2508:14 Gxctrl_2__iface_generic.w');
    return _v + _v;
  }
}

void ctxGenSCIfaceGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2514:6 ctxGenSCIfaceGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__iface_generic(a).v;
  final y = Gxctrl_2__iface_generic(b).w;
  sinkString(x + y);
}

abstract class CtxRunnerSCIfaceGeneric {
  void run(String src);
}

class CtxImplSCIfaceGeneric implements CtxRunnerSCIfaceGeneric {
  void run(String ctxArg) {
    p('fixture.dart:2530:8 CtxImplSCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    ctxGenSCIfaceGenericIn(ctxSIn);
  }
}

void ctrl_2__iface_generic() {
  p('fixture.dart:2537:6 ctrl_2__iface_generic');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceGeneric ctxR = CtxImplSCIfaceGeneric();
  ctxR.run(ctxS);
}

class Gxctrl_2__iface_closure {
  final String _v;
  Gxctrl_2__iface_closure(this._v);
  String get v {
    p('fixture.dart:2547:14 Gxctrl_2__iface_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2551:14 Gxctrl_2__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCIfaceClosure {
  void run(String src);
}

class CtxImplSCIfaceClosure implements CtxRunnerSCIfaceClosure {
  void run(String ctxArg) {
    p('fixture.dart:2562:8 CtxImplSCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2565:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final x = Gxctrl_2__iface_closure(a).v;
      final y = Gxctrl_2__iface_closure(b).w;
      sinkString(x + y);
    };
    ctxClIn();
  }
}

void ctrl_2__iface_closure() {
  p('fixture.dart:2578:6 ctrl_2__iface_closure');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceClosure ctxR = CtxImplSCIfaceClosure();
  ctxR.run(ctxS);
}

class Gxctrl_2__closure_call {
  final String _v;
  Gxctrl_2__closure_call(this._v);
  String get v {
    p('fixture.dart:2588:14 Gxctrl_2__closure_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2592:14 Gxctrl_2__closure_call.w');
    return _v + _v;
  }
}

void ctxCallSCClosureCallIn(String ctxSrc) {
  p('fixture.dart:2598:6 ctxCallSCClosureCallIn');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__closure_call(a).v;
  final y = Gxctrl_2__closure_call(b).w;
  sinkString(x + y);
}

void ctrl_2__closure_call() {
  p('fixture.dart:2608:6 ctrl_2__closure_call');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2611:17 func-lit');
    final ctxSIn = ctxArg;
    ctxCallSCClosureCallIn(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_2__closure_generic {
  final String _v;
  Gxctrl_2__closure_generic(this._v);
  String get v {
    p('fixture.dart:2622:14 Gxctrl_2__closure_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2626:14 Gxctrl_2__closure_generic.w');
    return _v + _v;
  }
}

void ctxGenSCClosureGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2632:6 ctxGenSCClosureGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__closure_generic(a).v;
  final y = Gxctrl_2__closure_generic(b).w;
  sinkString(x + y);
}

void ctrl_2__closure_generic() {
  p('fixture.dart:2643:6 ctrl_2__closure_generic');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2646:17 func-lit');
    final ctxSIn = ctxArg;
    ctxGenSCClosureGenericIn(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_2__closure_iface {
  final String _v;
  Gxctrl_2__closure_iface(this._v);
  String get v {
    p('fixture.dart:2657:14 Gxctrl_2__closure_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2661:14 Gxctrl_2__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCClosureIfaceIn {
  void run(String src);
}

class CtxImplSCClosureIfaceIn implements CtxRunnerSCClosureIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2672:8 CtxImplSCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__closure_iface(a).v;
    final y = Gxctrl_2__closure_iface(b).w;
    sinkString(x + y);
  }
}

void ctrl_2__closure_iface() {
  p('fixture.dart:2683:6 ctrl_2__closure_iface');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2686:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerSCClosureIfaceIn ctxRIn = CtxImplSCClosureIfaceIn();
    ctxRIn.run(ctxSIn);
  };
  ctxCl();
}

class Gxctrl_2__field_closure {
  final String _v;
  Gxctrl_2__field_closure(this._v);
  String get v {
    p('fixture.dart:2698:14 Gxctrl_2__field_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2702:14 Gxctrl_2__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxSCFieldClosure {
  String f = "";
}

void ctrl_2__field_closure() {
  p('fixture.dart:2712:6 ctrl_2__field_closure');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldClosure();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:2719:19 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__field_closure(a).v;
    final y = Gxctrl_2__field_closure(b).w;
    sinkString(x + y);
  };
  ctxClIn();
}

class Gxctrl_2__closure_field {
  final String _v;
  Gxctrl_2__closure_field(this._v);
  String get v {
    p('fixture.dart:2734:14 Gxctrl_2__closure_field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2738:14 Gxctrl_2__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxSCClosureFieldIn {
  String f = "";
}

void ctrl_2__closure_field() {
  p('fixture.dart:2748:6 ctrl_2__closure_field');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2751:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCClosureFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__closure_field(a).v;
    final y = Gxctrl_2__closure_field(b).w;
    sinkString(x + y);
  };
  ctxCl();
}

class Gxctrl_2__field_iface {
  final String _v;
  Gxctrl_2__field_iface(this._v);
  String get v {
    p('fixture.dart:2770:14 Gxctrl_2__field_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2774:14 Gxctrl_2__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCFieldIfaceIn {
  void run(String src);
}

class CtxImplSCFieldIfaceIn implements CtxRunnerSCFieldIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2785:8 CtxImplSCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__field_iface(a).v;
    final y = Gxctrl_2__field_iface(b).w;
    sinkString(x + y);
  }
}

class CtxBoxSCFieldIface {
  String f = "";
}

void ctrl_2__field_iface() {
  p('fixture.dart:2800:6 ctrl_2__field_iface');
  final ctxS = sourceString();
  final ctxB = CtxBoxSCFieldIface();
  ctxB.f = ctxS;
  final ctxArg = ctxB.f;
  final ctxSIn = ctxArg;
  final CtxRunnerSCFieldIfaceIn ctxRIn = CtxImplSCFieldIfaceIn();
  ctxRIn.run(ctxSIn);
}

class Gxctrl_2__iface_field {
  final String _v;
  Gxctrl_2__iface_field(this._v);
  String get v {
    p('fixture.dart:2814:14 Gxctrl_2__iface_field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2818:14 Gxctrl_2__iface_field.w');
    return _v + _v;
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
    p('fixture.dart:2833:8 CtxImplSCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxSCIfaceFieldIn();
    ctxBIn.f = ctxSIn;
    final ctxSrc = ctxBIn.f;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__iface_field(a).v;
    final y = Gxctrl_2__iface_field(b).w;
    sinkString(x + y);
  }
}

void ctrl_2__iface_field() {
  p('fixture.dart:2848:6 ctrl_2__iface_field');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceField ctxR = CtxImplSCIfaceField();
  ctxR.run(ctxS);
}

class Gxctrl_2__closure_closure {
  final String _v;
  Gxctrl_2__closure_closure(this._v);
  String get v {
    p('fixture.dart:2858:14 Gxctrl_2__closure_closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2862:14 Gxctrl_2__closure_closure.w');
    return _v + _v;
  }
}

void ctrl_2__closure_closure() {
  p('fixture.dart:2868:6 ctrl_2__closure_closure');
  final ctxArg = sourceString();
  final ctxCl = () {
    p('fixture.dart:2871:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:2874:21 func-lit');
      final u = ctxSrc;
      final a = "c10";
      final b = "c20";
      final x = Gxctrl_2__closure_closure(a).v;
      final y = Gxctrl_2__closure_closure(b).w;
      sinkString(x + y);
    };
    ctxClIn();
  };
  ctxCl();
}

class Gxctrl_2__iface_iface {
  final String _v;
  Gxctrl_2__iface_iface(this._v);
  String get v {
    p('fixture.dart:2891:14 Gxctrl_2__iface_iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2895:14 Gxctrl_2__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSCIfaceIfaceIn {
  void run(String src);
}

class CtxImplSCIfaceIfaceIn implements CtxRunnerSCIfaceIfaceIn {
  void run(String ctxSrc) {
    p('fixture.dart:2906:8 CtxImplSCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__iface_iface(a).v;
    final y = Gxctrl_2__iface_iface(b).w;
    sinkString(x + y);
  }
}

abstract class CtxRunnerSCIfaceIface {
  void run(String src);
}

class CtxImplSCIfaceIface implements CtxRunnerSCIfaceIface {
  void run(String ctxArg) {
    p('fixture.dart:2922:8 CtxImplSCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerSCIfaceIfaceIn ctxRIn = CtxImplSCIfaceIfaceIn();
    ctxRIn.run(ctxSIn);
  }
}

void ctrl_2__iface_iface() {
  p('fixture.dart:2930:6 ctrl_2__iface_iface');
  final ctxS = sourceString();
  final CtxRunnerSCIfaceIface ctxR = CtxImplSCIfaceIface();
  ctxR.run(ctxS);
}

class Gxctrl_2__generic_generic {
  final String _v;
  Gxctrl_2__generic_generic(this._v);
  String get v {
    p('fixture.dart:2940:14 Gxctrl_2__generic_generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:2944:14 Gxctrl_2__generic_generic.w');
    return _v + _v;
  }
}

void ctxGenSCGenericGenericIn<T extends String>(T ctxPIn) {
  p('fixture.dart:2950:6 ctxGenSCGenericGenericIn');
  final String ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__generic_generic(a).v;
  final y = Gxctrl_2__generic_generic(b).w;
  sinkString(x + y);
}

void ctrl_2__generic_generic() {
  p('fixture.dart:2961:6 ctrl_2__generic_generic');
  final ctxS = sourceString();
  ctxGenSCGenericGeneric(ctxS);
}

void ctxGenSCGenericGeneric<T extends String>(T ctxP) {
  p('fixture.dart:2967:6 ctxGenSCGenericGeneric');
  final String ctxArg = ctxP;
  final ctxSIn = ctxArg;
  ctxGenSCGenericGenericIn(ctxSIn);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call_generic': flow_getter_field__call_generic, 'flow_getter_field__call_iface': flow_getter_field__call_iface, 'flow_getter_field__call_closure': flow_getter_field__call_closure, 'flow_getter_field__generic_call': flow_getter_field__generic_call, 'flow_getter_field__generic_iface': flow_getter_field__generic_iface, 'flow_getter_field__generic_closure': flow_getter_field__generic_closure, 'flow_getter_field__iface_call': flow_getter_field__iface_call, 'flow_getter_field__iface_generic': flow_getter_field__iface_generic, 'flow_getter_field__iface_closure': flow_getter_field__iface_closure, 'flow_getter_field__closure_call': flow_getter_field__closure_call, 'flow_getter_field__closure_generic': flow_getter_field__closure_generic, 'flow_getter_field__closure_iface': flow_getter_field__closure_iface, 'flow_getter_field__field_closure': flow_getter_field__field_closure, 'flow_getter_field__closure_field': flow_getter_field__closure_field, 'flow_getter_field__field_iface': flow_getter_field__field_iface, 'flow_getter_field__iface_field': flow_getter_field__iface_field, 'flow_getter_field__closure_closure': flow_getter_field__closure_closure, 'flow_getter_field__iface_iface': flow_getter_field__iface_iface, 'flow_getter_field__generic_generic': flow_getter_field__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic, 'flow_getter_field_string__call_generic': flow_getter_field_string__call_generic, 'flow_getter_field_string__call_iface': flow_getter_field_string__call_iface, 'flow_getter_field_string__call_closure': flow_getter_field_string__call_closure, 'flow_getter_field_string__generic_call': flow_getter_field_string__generic_call, 'flow_getter_field_string__generic_iface': flow_getter_field_string__generic_iface, 'flow_getter_field_string__generic_closure': flow_getter_field_string__generic_closure, 'flow_getter_field_string__iface_call': flow_getter_field_string__iface_call, 'flow_getter_field_string__iface_generic': flow_getter_field_string__iface_generic, 'flow_getter_field_string__iface_closure': flow_getter_field_string__iface_closure, 'flow_getter_field_string__closure_call': flow_getter_field_string__closure_call, 'flow_getter_field_string__closure_generic': flow_getter_field_string__closure_generic, 'flow_getter_field_string__closure_iface': flow_getter_field_string__closure_iface, 'flow_getter_field_string__field_closure': flow_getter_field_string__field_closure, 'flow_getter_field_string__closure_field': flow_getter_field_string__closure_field, 'flow_getter_field_string__field_iface': flow_getter_field_string__field_iface, 'flow_getter_field_string__iface_field': flow_getter_field_string__iface_field, 'flow_getter_field_string__closure_closure': flow_getter_field_string__closure_closure, 'flow_getter_field_string__iface_iface': flow_getter_field_string__iface_iface, 'flow_getter_field_string__generic_generic': flow_getter_field_string__generic_generic, 'ctrl_2__call_generic': ctrl_2__call_generic, 'ctrl_2__call_iface': ctrl_2__call_iface, 'ctrl_2__call_closure': ctrl_2__call_closure, 'ctrl_2__generic_call': ctrl_2__generic_call, 'ctrl_2__generic_iface': ctrl_2__generic_iface, 'ctrl_2__generic_closure': ctrl_2__generic_closure, 'ctrl_2__iface_call': ctrl_2__iface_call, 'ctrl_2__iface_generic': ctrl_2__iface_generic, 'ctrl_2__iface_closure': ctrl_2__iface_closure, 'ctrl_2__closure_call': ctrl_2__closure_call, 'ctrl_2__closure_generic': ctrl_2__closure_generic, 'ctrl_2__closure_iface': ctrl_2__closure_iface, 'ctrl_2__field_closure': ctrl_2__field_closure, 'ctrl_2__closure_field': ctrl_2__closure_field, 'ctrl_2__field_iface': ctrl_2__field_iface, 'ctrl_2__iface_field': ctrl_2__iface_field, 'ctrl_2__closure_closure': ctrl_2__closure_closure, 'ctrl_2__iface_iface': ctrl_2__iface_iface, 'ctrl_2__generic_generic': ctrl_2__generic_generic};
