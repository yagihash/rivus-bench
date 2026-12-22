import 'tree.dart';
import 'u0000.dart';
import 'readout.dart';

const intSources = 3;
const stringSources = 3;

void run_int() {
  final spine = build(5);
  d0(spine);
  readout(spine[0]);
}

void run_string() {
  final spine = s_build(5);
  s_d0(spine);
  s_readout(spine[0]);
}
