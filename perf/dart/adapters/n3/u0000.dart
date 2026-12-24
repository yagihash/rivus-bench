import 'adapterlib.dart';
import 'bench.dart';

void logged(int v) {
  sink(1, v);
}

Driver build(int tag) {
  final other = source(2);
  Driver d = Real(source(0), other, other, other);
  d = Wrap0(d, (v) => logged(v), tag, other, other, other);
  d = Wrap1(d, tag, other, other, other);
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
  return d;
}

void s_u0() {
  s_build(sourceString(1)).transact((v) => sinkString(0, v));
}
