import 'bench.dart';
import 'wide.dart';

void u10() {
  var w = set_10(new_wide(), source(10));
  w = hop0(w);
  sink(20, get_10(w));
  sink(21, get_11(w));
}

void s_u10() {
  var w = s_set_10(s_new_wide(), sourceString(10));
  w = s_hop0(w);
  sinkString(20, s_get_10(w));
  sinkString(21, s_get_11(w));
}

void u11() {
  var w = set_11(new_wide(), source(11));
  w = hop0(w);
  sink(22, get_11(w));
  sink(23, get_12(w));
}

void s_u11() {
  var w = s_set_11(s_new_wide(), sourceString(11));
  w = s_hop0(w);
  sinkString(22, s_get_11(w));
  sinkString(23, s_get_12(w));
}
