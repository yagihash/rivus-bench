import 'package:wraplib/wraplib.dart';
import 'bench.dart';

void u0() {
  final held = source(0);
  sink(0, wrap3(() => held));
  sink(1, wrap3(() => 1));
}

void s_u0() {
  final held = sourceString(0);
  sinkString(0, s_wrap3(() => held));
  sinkString(1, s_wrap3(() => 'a'));
}
