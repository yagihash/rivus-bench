import 'package:adapterlib/adapterlib.dart';
import 'bench.dart';

void logged(int v) {
  sink(1, v);
}

Driver build(int tag) {
  final other = source(2);
  Driver d = Real(source(0), other, other, other);
  d = Wrap0(d, (v) => logged(v), tag, other, other, other);
  d = Wrap1(d, tag, other, other, other);
  d = Wrap2(d, tag, other, other, other);
  d = Wrap3(d, (v) => logged(v), tag, other, other, other);
  d = Wrap4(d, tag, other, other, other);
  d = Wrap5(d, tag, other, other, other);
  d = Wrap6(d, (v) => logged(v), tag, other, other, other);
  d = Wrap7(d, tag, other, other, other);
  d = Wrap8(d, tag, other, other, other);
  d = Wrap9(d, (v) => logged(v), tag, other, other, other);
  d = Wrap10(d, tag, other, other, other);
  return d;
}

void u0() {
  build(source(1)).transact((v) => sink(0, v));
}

void s_logged(String v) {
  sinkString(1, v);
}

SDriver s_build(String tag) {
  final other = sourceString(2);
  SDriver d = SReal(sourceString(0), other, other, other);
  d = SWrap0(d, (v) => s_logged(v), tag, other, other, other);
  d = SWrap1(d, tag, other, other, other);
  d = SWrap2(d, tag, other, other, other);
  d = SWrap3(d, (v) => s_logged(v), tag, other, other, other);
  d = SWrap4(d, tag, other, other, other);
  d = SWrap5(d, tag, other, other, other);
  d = SWrap6(d, (v) => s_logged(v), tag, other, other, other);
  d = SWrap7(d, tag, other, other, other);
  d = SWrap8(d, tag, other, other, other);
  d = SWrap9(d, (v) => s_logged(v), tag, other, other, other);
  d = SWrap10(d, tag, other, other, other);
  return d;
}

void s_u0() {
  s_build(sourceString(1)).transact((v) => sinkString(0, v));
}
