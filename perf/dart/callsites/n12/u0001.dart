import 'bench.dart';
import 'u0000.dart';

void u5() {
  sink(5, id(source(5)));
}

void s_u5() {
  sinkString(5, s_id(sourceString(5)));
}

void u6() {
  sink(6, id(source(6)));
}

void s_u6() {
  sinkString(6, s_id(sourceString(6)));
}

void u7() {
  sink(7, id(source(7)));
}

void s_u7() {
  sinkString(7, s_id(sourceString(7)));
}

void u8() {
  sink(8, id(source(8)));
}

void s_u8() {
  sinkString(8, s_id(sourceString(8)));
}

void u9() {
  sink(9, id(source(9)));
}

void s_u9() {
  sinkString(9, s_id(sourceString(9)));
}
