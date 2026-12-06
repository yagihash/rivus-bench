import 'bench.dart';
import 'u0000.dart';

void u10() {
  sink(10, id(source(10)));
}

void s_u10() {
  sinkString(10, s_id(sourceString(10)));
}

void u11() {
  sink(11, id(source(11)));
}

void s_u11() {
  sinkString(11, s_id(sourceString(11)));
}
