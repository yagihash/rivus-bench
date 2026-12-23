import 'package:wraplib/wraplib.dart';
import 'bench.dart';

void u0() {
  final held = source(0);
  sink(0, wrap12(() => held));
  sink(1, wrap12(() => 1));
}

void s_u0() {
  final held = sourceString(0);
  sinkString(0, s_wrap12(() => held));
  sinkString(1, s_wrap12(() => 'a'));
}
