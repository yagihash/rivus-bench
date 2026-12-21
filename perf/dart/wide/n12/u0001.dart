import 'bench.dart';
import 'wide.dart';

void u5() {
  var w = set_5(new_wide(), source(5));
  w = hop0(w);
  sink(10, get_5(w));
  sink(11, get_6(w));
}

void s_u5() {
  var w = s_set_5(s_new_wide(), sourceString(5));
  w = s_hop0(w);
  sinkString(10, s_get_5(w));
  sinkString(11, s_get_6(w));
}

void u6() {
  var w = set_6(new_wide(), source(6));
  w = hop0(w);
  sink(12, get_6(w));
  sink(13, get_7(w));
}

void s_u6() {
  var w = s_set_6(s_new_wide(), sourceString(6));
  w = s_hop0(w);
  sinkString(12, s_get_6(w));
  sinkString(13, s_get_7(w));
}

void u7() {
  var w = set_7(new_wide(), source(7));
  w = hop0(w);
  sink(14, get_7(w));
  sink(15, get_8(w));
}

void s_u7() {
  var w = s_set_7(s_new_wide(), sourceString(7));
  w = s_hop0(w);
  sinkString(14, s_get_7(w));
  sinkString(15, s_get_8(w));
}

void u8() {
  var w = set_8(new_wide(), source(8));
  w = hop0(w);
  sink(16, get_8(w));
  sink(17, get_9(w));
}

void s_u8() {
  var w = s_set_8(s_new_wide(), sourceString(8));
  w = s_hop0(w);
  sinkString(16, s_get_8(w));
  sinkString(17, s_get_9(w));
}

void u9() {
  var w = set_9(new_wide(), source(9));
  w = hop0(w);
  sink(18, get_9(w));
  sink(19, get_10(w));
}

void s_u9() {
  var w = s_set_9(s_new_wide(), sourceString(9));
  w = s_hop0(w);
  sinkString(18, s_get_9(w));
  sinkString(19, s_get_10(w));
}
