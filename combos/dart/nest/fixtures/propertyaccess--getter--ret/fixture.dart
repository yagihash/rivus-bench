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

int ctxGenECallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:23:5 ctxGenECallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call_generic(a).v;
  final y = Gxflow_getter_field__call_generic(b).w;
  return x + y;
}

int ctxCallECallGeneric(int ctxArg) {
  p('fixture.dart:34:5 ctxCallECallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenECallGenericIn(ctxSIn);
  return ctxRIn;
}

void flow_getter_field__call_generic() {
  p('fixture.dart:41:6 flow_getter_field__call_generic');
  final ctxS = source();
  final ctxR = ctxCallECallGeneric(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__call_iface {
  final int _v;
  Gxflow_getter_field__call_iface(this._v);
  int get v {
    p('fixture.dart:51:11 Gxflow_getter_field__call_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:55:11 Gxflow_getter_field__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerECallIfaceIn {
  int run(int src);
}

class CtxImplECallIfaceIn implements CtxRunnerECallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:66:7 CtxImplECallIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__call_iface(a).v;
    final y = Gxflow_getter_field__call_iface(b).w;
    return x + y;
  }
}

int ctxCallECallIface(int ctxArg) {
  p('fixture.dart:77:5 ctxCallECallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerECallIfaceIn ctxRIn = CtxImplECallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void flow_getter_field__call_iface() {
  p('fixture.dart:85:6 flow_getter_field__call_iface');
  final ctxS = source();
  final ctxR = ctxCallECallIface(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__call_closure {
  final int _v;
  Gxflow_getter_field__call_closure(this._v);
  int get v {
    p('fixture.dart:95:11 Gxflow_getter_field__call_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:99:11 Gxflow_getter_field__call_closure.w');
    return _v + _v;
  }
}

int ctxCallECallClosure(int ctxArg) {
  p('fixture.dart:105:5 ctxCallECallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:108:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__call_closure(a).v;
    final y = Gxflow_getter_field__call_closure(b).w;
    return x + y;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void flow_getter_field__call_closure() {
  p('fixture.dart:121:6 flow_getter_field__call_closure');
  final ctxS = source();
  final ctxR = ctxCallECallClosure(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__generic_call {
  final int _v;
  Gxflow_getter_field__generic_call(this._v);
  int get v {
    p('fixture.dart:131:11 Gxflow_getter_field__generic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:135:11 Gxflow_getter_field__generic_call.w');
    return _v + _v;
  }
}

int ctxCallEGenericCallIn(int ctxSrc) {
  p('fixture.dart:141:5 ctxCallEGenericCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic_call(a).v;
  final y = Gxflow_getter_field__generic_call(b).w;
  return x + y;
}

void flow_getter_field__generic_call() {
  p('fixture.dart:151:6 flow_getter_field__generic_call');
  final ctxS = source();
  final ctxR = ctxGenEGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenEGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:158:5 ctxGenEGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallEGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Gxflow_getter_field__generic_iface {
  final int _v;
  Gxflow_getter_field__generic_iface(this._v);
  int get v {
    p('fixture.dart:169:11 Gxflow_getter_field__generic_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:173:11 Gxflow_getter_field__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEGenericIfaceIn {
  int run(int src);
}

class CtxImplEGenericIfaceIn implements CtxRunnerEGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:184:7 CtxImplEGenericIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__generic_iface(a).v;
    final y = Gxflow_getter_field__generic_iface(b).w;
    return x + y;
  }
}

void flow_getter_field__generic_iface() {
  p('fixture.dart:195:6 flow_getter_field__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenEGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenEGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:202:5 ctxGenEGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerEGenericIfaceIn ctxRIn = CtxImplEGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Gxflow_getter_field__generic_closure {
  final int _v;
  Gxflow_getter_field__generic_closure(this._v);
  int get v {
    p('fixture.dart:214:11 Gxflow_getter_field__generic_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:218:11 Gxflow_getter_field__generic_closure.w');
    return _v + _v;
  }
}

void flow_getter_field__generic_closure() {
  p('fixture.dart:224:6 flow_getter_field__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenEGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenEGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:231:5 ctxGenEGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:235:19 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__generic_closure(a).v;
    final y = Gxflow_getter_field__generic_closure(b).w;
    return x + y;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Gxflow_getter_field__iface_call {
  final int _v;
  Gxflow_getter_field__iface_call(this._v);
  int get v {
    p('fixture.dart:251:11 Gxflow_getter_field__iface_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:255:11 Gxflow_getter_field__iface_call.w');
    return _v + _v;
  }
}

int ctxCallEIfaceCallIn(int ctxSrc) {
  p('fixture.dart:261:5 ctxCallEIfaceCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__iface_call(a).v;
  final y = Gxflow_getter_field__iface_call(b).w;
  return x + y;
}

abstract class CtxRunnerEIfaceCall {
  int run(int src);
}

class CtxImplEIfaceCall implements CtxRunnerEIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:276:7 CtxImplEIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_getter_field__iface_call() {
  p('fixture.dart:284:6 flow_getter_field__iface_call');
  final ctxS = source();
  final CtxRunnerEIfaceCall ctxR = CtxImplEIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__iface_generic {
  final int _v;
  Gxflow_getter_field__iface_generic(this._v);
  int get v {
    p('fixture.dart:295:11 Gxflow_getter_field__iface_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:299:11 Gxflow_getter_field__iface_generic.w');
    return _v + _v;
  }
}

int ctxGenEIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:305:5 ctxGenEIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__iface_generic(a).v;
  final y = Gxflow_getter_field__iface_generic(b).w;
  return x + y;
}

abstract class CtxRunnerEIfaceGeneric {
  int run(int src);
}

class CtxImplEIfaceGeneric implements CtxRunnerEIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:321:7 CtxImplEIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void flow_getter_field__iface_generic() {
  p('fixture.dart:329:6 flow_getter_field__iface_generic');
  final ctxS = source();
  final CtxRunnerEIfaceGeneric ctxR = CtxImplEIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__iface_closure {
  final int _v;
  Gxflow_getter_field__iface_closure(this._v);
  int get v {
    p('fixture.dart:340:11 Gxflow_getter_field__iface_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:344:11 Gxflow_getter_field__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEIfaceClosure {
  int run(int src);
}

class CtxImplEIfaceClosure implements CtxRunnerEIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:355:7 CtxImplEIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:358:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final x = Gxflow_getter_field__iface_closure(a).v;
      final y = Gxflow_getter_field__iface_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void flow_getter_field__iface_closure() {
  p('fixture.dart:372:6 flow_getter_field__iface_closure');
  final ctxS = source();
  final CtxRunnerEIfaceClosure ctxR = CtxImplEIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__closure_call {
  final int _v;
  Gxflow_getter_field__closure_call(this._v);
  int get v {
    p('fixture.dart:383:11 Gxflow_getter_field__closure_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:387:11 Gxflow_getter_field__closure_call.w');
    return _v + _v;
  }
}

int ctxCallEClosureCallIn(int ctxSrc) {
  p('fixture.dart:393:5 ctxCallEClosureCallIn');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__closure_call(a).v;
  final y = Gxflow_getter_field__closure_call(b).w;
  return x + y;
}

void flow_getter_field__closure_call() {
  p('fixture.dart:403:6 flow_getter_field__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:406:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallEClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__closure_generic {
  final int _v;
  Gxflow_getter_field__closure_generic(this._v);
  int get v {
    p('fixture.dart:419:11 Gxflow_getter_field__closure_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:423:11 Gxflow_getter_field__closure_generic.w');
    return _v + _v;
  }
}

int ctxGenEClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:429:5 ctxGenEClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__closure_generic(a).v;
  final y = Gxflow_getter_field__closure_generic(b).w;
  return x + y;
}

void flow_getter_field__closure_generic() {
  p('fixture.dart:440:6 flow_getter_field__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:443:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenEClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__closure_iface {
  final int _v;
  Gxflow_getter_field__closure_iface(this._v);
  int get v {
    p('fixture.dart:456:11 Gxflow_getter_field__closure_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:460:11 Gxflow_getter_field__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEClosureIfaceIn {
  int run(int src);
}

class CtxImplEClosureIfaceIn implements CtxRunnerEClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:471:7 CtxImplEClosureIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure_iface(a).v;
    final y = Gxflow_getter_field__closure_iface(b).w;
    return x + y;
  }
}

void flow_getter_field__closure_iface() {
  p('fixture.dart:482:6 flow_getter_field__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:485:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerEClosureIfaceIn ctxRIn = CtxImplEClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__field_closure {
  final int _v;
  Gxflow_getter_field__field_closure(this._v);
  int get v {
    p('fixture.dart:499:11 Gxflow_getter_field__field_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:503:11 Gxflow_getter_field__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxEFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:512:8 CtxBoxEFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:515:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final x = Gxflow_getter_field__field_closure(a).v;
      final y = Gxflow_getter_field__field_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void flow_getter_field__field_closure() {
  p('fixture.dart:529:6 flow_getter_field__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxEFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_getter_field__closure_field {
  final int _v;
  Gxflow_getter_field__closure_field(this._v);
  int get v {
    p('fixture.dart:541:11 Gxflow_getter_field__closure_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:545:11 Gxflow_getter_field__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxEClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:554:8 CtxBoxEClosureFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure_field(a).v;
    final y = Gxflow_getter_field__closure_field(b).w;
    this.f = x + y;
  }
}

void flow_getter_field__closure_field() {
  p('fixture.dart:565:6 flow_getter_field__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:568:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__field_iface {
  final int _v;
  Gxflow_getter_field__field_iface(this._v);
  int get v {
    p('fixture.dart:583:11 Gxflow_getter_field__field_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:587:11 Gxflow_getter_field__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEFieldIfaceIn {
  int run(int src);
}

class CtxImplEFieldIfaceIn implements CtxRunnerEFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:598:7 CtxImplEFieldIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__field_iface(a).v;
    final y = Gxflow_getter_field__field_iface(b).w;
    return x + y;
  }
}

class CtxBoxEFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:612:8 CtxBoxEFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEFieldIfaceIn ctxRIn = CtxImplEFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void flow_getter_field__field_iface() {
  p('fixture.dart:621:6 flow_getter_field__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxEFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_getter_field__iface_field {
  final int _v;
  Gxflow_getter_field__iface_field(this._v);
  int get v {
    p('fixture.dart:633:11 Gxflow_getter_field__iface_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:637:11 Gxflow_getter_field__iface_field.w');
    return _v + _v;
  }
}

class CtxBoxEIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:646:8 CtxBoxEIfaceFieldIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface_field(a).v;
    final y = Gxflow_getter_field__iface_field(b).w;
    this.f = x + y;
  }
}

abstract class CtxRunnerEIfaceField {
  int run(int src);
}

class CtxImplEIfaceField implements CtxRunnerEIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:662:7 CtxImplEIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxEIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void flow_getter_field__iface_field() {
  p('fixture.dart:672:6 flow_getter_field__iface_field');
  final ctxS = source();
  final CtxRunnerEIfaceField ctxR = CtxImplEIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__closure_closure {
  final int _v;
  Gxflow_getter_field__closure_closure(this._v);
  int get v {
    p('fixture.dart:683:11 Gxflow_getter_field__closure_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:687:11 Gxflow_getter_field__closure_closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure_closure() {
  p('fixture.dart:693:6 flow_getter_field__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:696:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:699:21 func-lit');
      final u = 30;
      final a = ctxSrc;
      final b = 20;
      final x = Gxflow_getter_field__closure_closure(a).v;
      final y = Gxflow_getter_field__closure_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__iface_iface {
  final int _v;
  Gxflow_getter_field__iface_iface(this._v);
  int get v {
    p('fixture.dart:718:11 Gxflow_getter_field__iface_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:722:11 Gxflow_getter_field__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerEIfaceIfaceIn {
  int run(int src);
}

class CtxImplEIfaceIfaceIn implements CtxRunnerEIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:733:7 CtxImplEIfaceIfaceIn.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface_iface(a).v;
    final y = Gxflow_getter_field__iface_iface(b).w;
    return x + y;
  }
}

abstract class CtxRunnerEIfaceIface {
  int run(int src);
}

class CtxImplEIfaceIface implements CtxRunnerEIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:749:7 CtxImplEIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerEIfaceIfaceIn ctxRIn = CtxImplEIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void flow_getter_field__iface_iface() {
  p('fixture.dart:758:6 flow_getter_field__iface_iface');
  final ctxS = source();
  final CtxRunnerEIfaceIface ctxR = CtxImplEIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__generic_generic {
  final int _v;
  Gxflow_getter_field__generic_generic(this._v);
  int get v {
    p('fixture.dart:769:11 Gxflow_getter_field__generic_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:773:11 Gxflow_getter_field__generic_generic.w');
    return _v + _v;
  }
}

int ctxGenEGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:779:5 ctxGenEGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic_generic(a).v;
  final y = Gxflow_getter_field__generic_generic(b).w;
  return x + y;
}

void flow_getter_field__generic_generic() {
  p('fixture.dart:790:6 flow_getter_field__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenEGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenEGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:797:5 ctxGenEGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenEGenericGenericIn(ctxSIn);
  return ctxRIn;
}

class Gxctrl_1__call_generic {
  final int _v;
  Gxctrl_1__call_generic(this._v);
  int get v {
    p('fixture.dart:808:11 Gxctrl_1__call_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:812:11 Gxctrl_1__call_generic.w');
    return _v + _v;
  }
}

int ctxGenCCallGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:818:5 ctxGenCCallGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call_generic(a).v;
  final y = Gxctrl_1__call_generic(b).w;
  return x + y;
}

int ctxCallCCallGeneric(int ctxArg) {
  p('fixture.dart:829:5 ctxCallCCallGeneric');
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCCallGenericIn(ctxSIn);
  return ctxRIn;
}

void ctrl_1__call_generic() {
  p('fixture.dart:836:6 ctrl_1__call_generic');
  final ctxS = source();
  final ctxR = ctxCallCCallGeneric(ctxS);
  sink(ctxR);
}

class Gxctrl_1__call_iface {
  final int _v;
  Gxctrl_1__call_iface(this._v);
  int get v {
    p('fixture.dart:846:11 Gxctrl_1__call_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:850:11 Gxctrl_1__call_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCCallIfaceIn {
  int run(int src);
}

class CtxImplCCallIfaceIn implements CtxRunnerCCallIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:861:7 CtxImplCCallIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__call_iface(a).v;
    final y = Gxctrl_1__call_iface(b).w;
    return x + y;
  }
}

int ctxCallCCallIface(int ctxArg) {
  p('fixture.dart:872:5 ctxCallCCallIface');
  final ctxSIn = ctxArg;
  final CtxRunnerCCallIfaceIn ctxRIn = CtxImplCCallIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

void ctrl_1__call_iface() {
  p('fixture.dart:880:6 ctrl_1__call_iface');
  final ctxS = source();
  final ctxR = ctxCallCCallIface(ctxS);
  sink(ctxR);
}

class Gxctrl_1__call_closure {
  final int _v;
  Gxctrl_1__call_closure(this._v);
  int get v {
    p('fixture.dart:890:11 Gxctrl_1__call_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:894:11 Gxctrl_1__call_closure.w');
    return _v + _v;
  }
}

int ctxCallCCallClosure(int ctxArg) {
  p('fixture.dart:900:5 ctxCallCCallClosure');
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:903:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__call_closure(a).v;
    final y = Gxctrl_1__call_closure(b).w;
    return x + y;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

void ctrl_1__call_closure() {
  p('fixture.dart:916:6 ctrl_1__call_closure');
  final ctxS = source();
  final ctxR = ctxCallCCallClosure(ctxS);
  sink(ctxR);
}

class Gxctrl_1__generic_call {
  final int _v;
  Gxctrl_1__generic_call(this._v);
  int get v {
    p('fixture.dart:926:11 Gxctrl_1__generic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:930:11 Gxctrl_1__generic_call.w');
    return _v + _v;
  }
}

int ctxCallCGenericCallIn(int ctxSrc) {
  p('fixture.dart:936:5 ctxCallCGenericCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic_call(a).v;
  final y = Gxctrl_1__generic_call(b).w;
  return x + y;
}

void ctrl_1__generic_call() {
  p('fixture.dart:946:6 ctrl_1__generic_call');
  final ctxS = source();
  final ctxR = ctxGenCGenericCall(ctxS);
  sink(ctxR);
}

int ctxGenCGenericCall<T extends int>(T ctxP) {
  p('fixture.dart:953:5 ctxGenCGenericCall');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxCallCGenericCallIn(ctxSIn);
  return ctxRIn;
}

class Gxctrl_1__generic_iface {
  final int _v;
  Gxctrl_1__generic_iface(this._v);
  int get v {
    p('fixture.dart:964:11 Gxctrl_1__generic_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:968:11 Gxctrl_1__generic_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCGenericIfaceIn {
  int run(int src);
}

class CtxImplCGenericIfaceIn implements CtxRunnerCGenericIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:979:7 CtxImplCGenericIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__generic_iface(a).v;
    final y = Gxctrl_1__generic_iface(b).w;
    return x + y;
  }
}

void ctrl_1__generic_iface() {
  p('fixture.dart:990:6 ctrl_1__generic_iface');
  final ctxS = source();
  final ctxR = ctxGenCGenericIface(ctxS);
  sink(ctxR);
}

int ctxGenCGenericIface<T extends int>(T ctxP) {
  p('fixture.dart:997:5 ctxGenCGenericIface');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final CtxRunnerCGenericIfaceIn ctxRIn = CtxImplCGenericIfaceIn();
  final ctxVIn = ctxRIn.run(ctxSIn);
  return ctxVIn;
}

class Gxctrl_1__generic_closure {
  final int _v;
  Gxctrl_1__generic_closure(this._v);
  int get v {
    p('fixture.dart:1009:11 Gxctrl_1__generic_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1013:11 Gxctrl_1__generic_closure.w');
    return _v + _v;
  }
}

void ctrl_1__generic_closure() {
  p('fixture.dart:1019:6 ctrl_1__generic_closure');
  final ctxS = source();
  final ctxR = ctxGenCGenericClosure(ctxS);
  sink(ctxR);
}

int ctxGenCGenericClosure<T extends int>(T ctxP) {
  p('fixture.dart:1026:5 ctxGenCGenericClosure');
  final int ctxArg = ctxP;
  final ctxSrc = ctxArg;
  final ctxClIn = () {
    p('fixture.dart:1030:19 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__generic_closure(a).v;
    final y = Gxctrl_1__generic_closure(b).w;
    return x + y;
  };
  final ctxRIn = ctxClIn();
  return ctxRIn;
}

class Gxctrl_1__iface_call {
  final int _v;
  Gxctrl_1__iface_call(this._v);
  int get v {
    p('fixture.dart:1046:11 Gxctrl_1__iface_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1050:11 Gxctrl_1__iface_call.w');
    return _v + _v;
  }
}

int ctxCallCIfaceCallIn(int ctxSrc) {
  p('fixture.dart:1056:5 ctxCallCIfaceCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__iface_call(a).v;
  final y = Gxctrl_1__iface_call(b).w;
  return x + y;
}

abstract class CtxRunnerCIfaceCall {
  int run(int src);
}

class CtxImplCIfaceCall implements CtxRunnerCIfaceCall {
  int run(int ctxArg) {
    p('fixture.dart:1071:7 CtxImplCIfaceCall.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCIfaceCallIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_call() {
  p('fixture.dart:1079:6 ctrl_1__iface_call');
  final ctxS = source();
  final CtxRunnerCIfaceCall ctxR = CtxImplCIfaceCall();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__iface_generic {
  final int _v;
  Gxctrl_1__iface_generic(this._v);
  int get v {
    p('fixture.dart:1090:11 Gxctrl_1__iface_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1094:11 Gxctrl_1__iface_generic.w');
    return _v + _v;
  }
}

int ctxGenCIfaceGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1100:5 ctxGenCIfaceGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__iface_generic(a).v;
  final y = Gxctrl_1__iface_generic(b).w;
  return x + y;
}

abstract class CtxRunnerCIfaceGeneric {
  int run(int src);
}

class CtxImplCIfaceGeneric implements CtxRunnerCIfaceGeneric {
  int run(int ctxArg) {
    p('fixture.dart:1116:7 CtxImplCIfaceGeneric.run');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCIfaceGenericIn(ctxSIn);
    return ctxRIn;
  }
}

void ctrl_1__iface_generic() {
  p('fixture.dart:1124:6 ctrl_1__iface_generic');
  final ctxS = source();
  final CtxRunnerCIfaceGeneric ctxR = CtxImplCIfaceGeneric();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__iface_closure {
  final int _v;
  Gxctrl_1__iface_closure(this._v);
  int get v {
    p('fixture.dart:1135:11 Gxctrl_1__iface_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1139:11 Gxctrl_1__iface_closure.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCIfaceClosure {
  int run(int src);
}

class CtxImplCIfaceClosure implements CtxRunnerCIfaceClosure {
  int run(int ctxArg) {
    p('fixture.dart:1150:7 CtxImplCIfaceClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1153:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final x = Gxctrl_1__iface_closure(a).v;
      final y = Gxctrl_1__iface_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  }
}

void ctrl_1__iface_closure() {
  p('fixture.dart:1167:6 ctrl_1__iface_closure');
  final ctxS = source();
  final CtxRunnerCIfaceClosure ctxR = CtxImplCIfaceClosure();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__closure_call {
  final int _v;
  Gxctrl_1__closure_call(this._v);
  int get v {
    p('fixture.dart:1178:11 Gxctrl_1__closure_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1182:11 Gxctrl_1__closure_call.w');
    return _v + _v;
  }
}

int ctxCallCClosureCallIn(int ctxSrc) {
  p('fixture.dart:1188:5 ctxCallCClosureCallIn');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__closure_call(a).v;
  final y = Gxctrl_1__closure_call(b).w;
  return x + y;
}

void ctrl_1__closure_call() {
  p('fixture.dart:1198:6 ctrl_1__closure_call');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1201:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxCallCClosureCallIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__closure_generic {
  final int _v;
  Gxctrl_1__closure_generic(this._v);
  int get v {
    p('fixture.dart:1214:11 Gxctrl_1__closure_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1218:11 Gxctrl_1__closure_generic.w');
    return _v + _v;
  }
}

int ctxGenCClosureGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1224:5 ctxGenCClosureGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__closure_generic(a).v;
  final y = Gxctrl_1__closure_generic(b).w;
  return x + y;
}

void ctrl_1__closure_generic() {
  p('fixture.dart:1235:6 ctrl_1__closure_generic');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1238:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxRIn = ctxGenCClosureGenericIn(ctxSIn);
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__closure_iface {
  final int _v;
  Gxctrl_1__closure_iface(this._v);
  int get v {
    p('fixture.dart:1251:11 Gxctrl_1__closure_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1255:11 Gxctrl_1__closure_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCClosureIfaceIn {
  int run(int src);
}

class CtxImplCClosureIfaceIn implements CtxRunnerCClosureIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1266:7 CtxImplCClosureIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure_iface(a).v;
    final y = Gxctrl_1__closure_iface(b).w;
    return x + y;
  }
}

void ctrl_1__closure_iface() {
  p('fixture.dart:1277:6 ctrl_1__closure_iface');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1280:17 func-lit');
    final ctxSIn = ctxArg;
    final CtxRunnerCClosureIfaceIn ctxRIn = CtxImplCClosureIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__field_closure {
  final int _v;
  Gxctrl_1__field_closure(this._v);
  int get v {
    p('fixture.dart:1294:11 Gxctrl_1__field_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1298:11 Gxctrl_1__field_closure.w');
    return _v + _v;
  }
}

class CtxBoxCFieldClosure {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1307:8 CtxBoxCFieldClosure.run');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1310:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final x = Gxctrl_1__field_closure(a).v;
      final y = Gxctrl_1__field_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    this.f = ctxRIn;
  }
}

void ctrl_1__field_closure() {
  p('fixture.dart:1324:6 ctrl_1__field_closure');
  final ctxS = source();
  final ctxB = CtxBoxCFieldClosure();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxctrl_1__closure_field {
  final int _v;
  Gxctrl_1__closure_field(this._v);
  int get v {
    p('fixture.dart:1336:11 Gxctrl_1__closure_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1340:11 Gxctrl_1__closure_field.w');
    return _v + _v;
  }
}

class CtxBoxCClosureFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1349:8 CtxBoxCClosureFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure_field(a).v;
    final y = Gxctrl_1__closure_field(b).w;
    this.f = x + y;
  }
}

void ctrl_1__closure_field() {
  p('fixture.dart:1360:6 ctrl_1__closure_field');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1363:17 func-lit');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCClosureFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__field_iface {
  final int _v;
  Gxctrl_1__field_iface(this._v);
  int get v {
    p('fixture.dart:1378:11 Gxctrl_1__field_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1382:11 Gxctrl_1__field_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCFieldIfaceIn {
  int run(int src);
}

class CtxImplCFieldIfaceIn implements CtxRunnerCFieldIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1393:7 CtxImplCFieldIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__field_iface(a).v;
    final y = Gxctrl_1__field_iface(b).w;
    return x + y;
  }
}

class CtxBoxCFieldIface {
  int f = 0;

  void run(int ctxArg) {
    p('fixture.dart:1407:8 CtxBoxCFieldIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCFieldIfaceIn ctxRIn = CtxImplCFieldIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    this.f = ctxVIn;
  }
}

void ctrl_1__field_iface() {
  p('fixture.dart:1416:6 ctrl_1__field_iface');
  final ctxS = source();
  final ctxB = CtxBoxCFieldIface();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxctrl_1__iface_field {
  final int _v;
  Gxctrl_1__iface_field(this._v);
  int get v {
    p('fixture.dart:1428:11 Gxctrl_1__iface_field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1432:11 Gxctrl_1__iface_field.w');
    return _v + _v;
  }
}

class CtxBoxCIfaceFieldIn {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:1441:8 CtxBoxCIfaceFieldIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface_field(a).v;
    final y = Gxctrl_1__iface_field(b).w;
    this.f = x + y;
  }
}

abstract class CtxRunnerCIfaceField {
  int run(int src);
}

class CtxImplCIfaceField implements CtxRunnerCIfaceField {
  int run(int ctxArg) {
    p('fixture.dart:1457:7 CtxImplCIfaceField.run');
    final ctxSIn = ctxArg;
    final ctxBIn = CtxBoxCIfaceFieldIn();
    ctxBIn.run(ctxSIn);
    final ctxRIn = ctxBIn.f;
    return ctxRIn;
  }
}

void ctrl_1__iface_field() {
  p('fixture.dart:1467:6 ctrl_1__iface_field');
  final ctxS = source();
  final CtxRunnerCIfaceField ctxR = CtxImplCIfaceField();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__closure_closure {
  final int _v;
  Gxctrl_1__closure_closure(this._v);
  int get v {
    p('fixture.dart:1478:11 Gxctrl_1__closure_closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1482:11 Gxctrl_1__closure_closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure_closure() {
  p('fixture.dart:1488:6 ctrl_1__closure_closure');
  final ctxArg = source();
  final ctxCl = () {
    p('fixture.dart:1491:17 func-lit');
    final ctxSrc = ctxArg;
    final ctxClIn = () {
      p('fixture.dart:1494:21 func-lit');
      final u = ctxSrc;
      final a = 10;
      final b = 20;
      final x = Gxctrl_1__closure_closure(a).v;
      final y = Gxctrl_1__closure_closure(b).w;
      return x + y;
    };
    final ctxRIn = ctxClIn();
    return ctxRIn;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__iface_iface {
  final int _v;
  Gxctrl_1__iface_iface(this._v);
  int get v {
    p('fixture.dart:1513:11 Gxctrl_1__iface_iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1517:11 Gxctrl_1__iface_iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerCIfaceIfaceIn {
  int run(int src);
}

class CtxImplCIfaceIfaceIn implements CtxRunnerCIfaceIfaceIn {
  int run(int ctxSrc) {
    p('fixture.dart:1528:7 CtxImplCIfaceIfaceIn.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface_iface(a).v;
    final y = Gxctrl_1__iface_iface(b).w;
    return x + y;
  }
}

abstract class CtxRunnerCIfaceIface {
  int run(int src);
}

class CtxImplCIfaceIface implements CtxRunnerCIfaceIface {
  int run(int ctxArg) {
    p('fixture.dart:1544:7 CtxImplCIfaceIface.run');
    final ctxSIn = ctxArg;
    final CtxRunnerCIfaceIfaceIn ctxRIn = CtxImplCIfaceIfaceIn();
    final ctxVIn = ctxRIn.run(ctxSIn);
    return ctxVIn;
  }
}

void ctrl_1__iface_iface() {
  p('fixture.dart:1553:6 ctrl_1__iface_iface');
  final ctxS = source();
  final CtxRunnerCIfaceIface ctxR = CtxImplCIfaceIface();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__generic_generic {
  final int _v;
  Gxctrl_1__generic_generic(this._v);
  int get v {
    p('fixture.dart:1564:11 Gxctrl_1__generic_generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1568:11 Gxctrl_1__generic_generic.w');
    return _v + _v;
  }
}

int ctxGenCGenericGenericIn<T extends int>(T ctxPIn) {
  p('fixture.dart:1574:5 ctxGenCGenericGenericIn');
  final int ctxSrc = ctxPIn;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic_generic(a).v;
  final y = Gxctrl_1__generic_generic(b).w;
  return x + y;
}

void ctrl_1__generic_generic() {
  p('fixture.dart:1585:6 ctrl_1__generic_generic');
  final ctxS = source();
  final ctxR = ctxGenCGenericGeneric(ctxS);
  sink(ctxR);
}

int ctxGenCGenericGeneric<T extends int>(T ctxP) {
  p('fixture.dart:1592:5 ctxGenCGenericGeneric');
  final int ctxArg = ctxP;
  final ctxSIn = ctxArg;
  final ctxRIn = ctxGenCGenericGenericIn(ctxSIn);
  return ctxRIn;
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call_generic': flow_getter_field__call_generic, 'flow_getter_field__call_iface': flow_getter_field__call_iface, 'flow_getter_field__call_closure': flow_getter_field__call_closure, 'flow_getter_field__generic_call': flow_getter_field__generic_call, 'flow_getter_field__generic_iface': flow_getter_field__generic_iface, 'flow_getter_field__generic_closure': flow_getter_field__generic_closure, 'flow_getter_field__iface_call': flow_getter_field__iface_call, 'flow_getter_field__iface_generic': flow_getter_field__iface_generic, 'flow_getter_field__iface_closure': flow_getter_field__iface_closure, 'flow_getter_field__closure_call': flow_getter_field__closure_call, 'flow_getter_field__closure_generic': flow_getter_field__closure_generic, 'flow_getter_field__closure_iface': flow_getter_field__closure_iface, 'flow_getter_field__field_closure': flow_getter_field__field_closure, 'flow_getter_field__closure_field': flow_getter_field__closure_field, 'flow_getter_field__field_iface': flow_getter_field__field_iface, 'flow_getter_field__iface_field': flow_getter_field__iface_field, 'flow_getter_field__closure_closure': flow_getter_field__closure_closure, 'flow_getter_field__iface_iface': flow_getter_field__iface_iface, 'flow_getter_field__generic_generic': flow_getter_field__generic_generic, 'ctrl_1__call_generic': ctrl_1__call_generic, 'ctrl_1__call_iface': ctrl_1__call_iface, 'ctrl_1__call_closure': ctrl_1__call_closure, 'ctrl_1__generic_call': ctrl_1__generic_call, 'ctrl_1__generic_iface': ctrl_1__generic_iface, 'ctrl_1__generic_closure': ctrl_1__generic_closure, 'ctrl_1__iface_call': ctrl_1__iface_call, 'ctrl_1__iface_generic': ctrl_1__iface_generic, 'ctrl_1__iface_closure': ctrl_1__iface_closure, 'ctrl_1__closure_call': ctrl_1__closure_call, 'ctrl_1__closure_generic': ctrl_1__closure_generic, 'ctrl_1__closure_iface': ctrl_1__closure_iface, 'ctrl_1__field_closure': ctrl_1__field_closure, 'ctrl_1__closure_field': ctrl_1__closure_field, 'ctrl_1__field_iface': ctrl_1__field_iface, 'ctrl_1__iface_field': ctrl_1__iface_field, 'ctrl_1__closure_closure': ctrl_1__closure_closure, 'ctrl_1__iface_iface': ctrl_1__iface_iface, 'ctrl_1__generic_generic': ctrl_1__generic_generic};
