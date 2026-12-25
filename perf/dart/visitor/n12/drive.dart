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

void drive() {
  final vs = <Visitor>[];
  build0(vs);
  final root = N0(N1(N2(N3(Leaf()))));
  var x = source(12);
  for (final v in vs) {
    x = root.accept(v, x);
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

void s_drive() {
  final vs = <S_Visitor>[];
  s_build0(vs);
  final root = S_N0(S_N1(S_N2(S_N3(S_Leaf()))));
  var x = sourceString(12);
  for (final v in vs) {
    x = root.accept(v, x);
  }
  sinkString(12, x);
}
