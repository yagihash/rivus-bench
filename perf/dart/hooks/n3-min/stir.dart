import 'hub.dart';

void stir0(Hub h, int x) {
  h.fire(0, x);
}

void s_stir0(s_Hub h, String x) {
  h.fire(0, x);
}
