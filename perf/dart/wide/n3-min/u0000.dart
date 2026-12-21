import 'bench.dart';
import 'wide.dart';

void u0() {
  var w = set_0(new_wide(), source(0));
  w = hop0(w);
  sink(0, get_0(w));
  sink(1, get_1(w));
}

void s_u0() {
  var w = s_set_0(s_new_wide(), sourceString(0));
  w = s_hop0(w);
  sinkString(0, s_get_0(w));
  sinkString(1, s_get_1(w));
}

void u1() {
  var w = set_1(new_wide(), source(1));
  w = hop0(w);
  sink(2, get_1(w));
  sink(3, get_0(w));
}

void s_u1() {
  var w = s_set_1(s_new_wide(), sourceString(1));
  w = s_hop0(w);
  sinkString(2, s_get_1(w));
  sinkString(3, s_get_0(w));
}

void u2() {
  var w = set_0(new_wide(), source(2));
  w = hop0(w);
  sink(4, get_0(w));
  sink(5, get_1(w));
}

void s_u2() {
  var w = s_set_0(s_new_wide(), sourceString(2));
  w = s_hop0(w);
  sinkString(4, s_get_0(w));
  sinkString(5, s_get_1(w));
}
