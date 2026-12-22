import 'bench.dart';
import 'tree.dart';

void d0(List<Node> spine) {
  spine[0].put(source(0), source(2), 3);
  spine[1].put(1, 1, 3);
  spine[0].put(source(1), 1, 3);
}

void s_d0(List<NodeS> spine) {
  spine[0].put(sourceString(0), sourceString(2), 3);
  spine[1].put('a', 'a', 3);
  spine[0].put(sourceString(1), 'a', 3);
}
