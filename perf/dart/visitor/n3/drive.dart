import 'bench.dart';
import 'nodes.dart';
import 'u0000.dart';

void build0(List<Visitor> vs) {
  vs.add(V0());
  vs.add(V1());
  vs.add(V2());
}

void drive() {
  final vs = <Visitor>[];
  build0(vs);
  final root = N0(N1(N2(N3(Leaf()))));
  var x = source(3);
  for (final v in vs) {
    x = root.accept(v, x);
  }
  sink(3, x);
}

void s_build0(List<S_Visitor> vs) {
  vs.add(S_V0());
  vs.add(S_V1());
  vs.add(S_V2());
}

void s_drive() {
  final vs = <S_Visitor>[];
  s_build0(vs);
  final root = S_N0(S_N1(S_N2(S_N3(S_Leaf()))));
  var x = sourceString(3);
  for (final v in vs) {
    x = root.accept(v, x);
  }
  sinkString(3, x);
}
