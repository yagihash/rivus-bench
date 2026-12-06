import 'bench.dart';
import 'u0000.dart';

const intSources = 2;
const stringSources = 2;

void run_int() {
  sink(3, r0(source(0), source(1), 3));
}

void run_string() {
  sinkString(3, s_r0(sourceString(0), sourceString(1), 3));
}
