import 'bench.dart';
import 'nodes.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

void build0(List<Visitor> vs) {
  vs.add(V0());
  vs.add(V1());
  vs.add(V2());
  vs.add(V3());
  vs.add(V4());
  vs.add(V5());
  vs.add(V6());
  vs.add(V7());
  vs.add(V8());
  vs.add(V9());
  vs.add(V10());
  vs.add(V11());
}

void link0(List<Visitor> vs) {
  (vs[0] as V0).next = vs[1];
  (vs[1] as V1).next = vs[2];
  (vs[2] as V2).next = vs[3];
  (vs[3] as V3).next = vs[4];
  (vs[4] as V4).next = vs[5];
  (vs[5] as V5).next = vs[6];
  (vs[6] as V6).next = vs[7];
  (vs[7] as V7).next = vs[8];
  (vs[8] as V8).next = vs[9];
  (vs[9] as V9).next = vs[10];
  (vs[10] as V10).next = vs[11];
  (vs[11] as V11).next = vs[0];
}

void drive() {
  final vs = <Visitor>[];
  build0(vs);
  link0(vs);
  final root = N0(N1(N2(N3(Leaf()))));
  for (final v in vs) {
    root.accept(v, 1, -1);
  }
  var x = source(12);
  for (var i = 0; i < 12; i++) {
    x = root.accept(vs[i - i % 4], x, i);
  }
  sink(12, x);
}

void s_build0(List<S_Visitor> vs) {
  vs.add(S_V0());
  vs.add(S_V1());
  vs.add(S_V2());
  vs.add(S_V3());
  vs.add(S_V4());
  vs.add(S_V5());
  vs.add(S_V6());
  vs.add(S_V7());
  vs.add(S_V8());
  vs.add(S_V9());
  vs.add(S_V10());
  vs.add(S_V11());
}

void s_link0(List<S_Visitor> vs) {
  (vs[0] as S_V0).next = vs[1];
  (vs[1] as S_V1).next = vs[2];
  (vs[2] as S_V2).next = vs[3];
  (vs[3] as S_V3).next = vs[4];
  (vs[4] as S_V4).next = vs[5];
  (vs[5] as S_V5).next = vs[6];
  (vs[6] as S_V6).next = vs[7];
  (vs[7] as S_V7).next = vs[8];
  (vs[8] as S_V8).next = vs[9];
  (vs[9] as S_V9).next = vs[10];
  (vs[10] as S_V10).next = vs[11];
  (vs[11] as S_V11).next = vs[0];
}

void s_drive() {
  final vs = <S_Visitor>[];
  s_build0(vs);
  s_link0(vs);
  final root = S_N0(S_N1(S_N2(S_N3(S_Leaf()))));
  for (final v in vs) {
    root.accept(v, 'a', -1);
  }
  var x = sourceString(12);
  for (var i = 0; i < 12; i++) {
    x = root.accept(vs[i - i % 4], x, i);
  }
  sinkString(12, x);
}
