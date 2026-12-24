import 'package:unwindlib/unwindlib.dart';
import 'bench.dart';

void u0() {
  final b = Builder(source(0));
  try {
    level0(b, source(2), source(1));
  } on Failure catch (e) {
    sink(0, e.node.attr);
    sink(1, e.builder.root.name);
  }
  sink(2, b.root.name);
}

void s_u0() {
  final b = SBuilder(sourceString(0));
  try {
    s_level0(b, sourceString(2), sourceString(1));
  } on SFailure catch (e) {
    sinkString(0, e.node.attr);
    sinkString(1, e.builder.root.name);
  }
  sinkString(2, b.root.name);
}
