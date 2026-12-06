import 'bench.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

const intSources = 2;
const stringSources = 2;

void run_int() {
  c0(source(0), source(1));
}

void run_string() {
  s_c0(sourceString(0), sourceString(1));
}
