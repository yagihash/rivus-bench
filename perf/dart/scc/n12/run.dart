import 'bench.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

const intSources = 2;
const stringSources = 2;

void run_int() {
  sink(12, r0(source(0), source(1), 12));
}

void run_string() {
  sinkString(12, s_r0(sourceString(0), sourceString(1), 12));
}
