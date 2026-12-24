import 'app.dart';
import 'u0000.dart';

const intSources = 4;
const stringSources = 4;

void run_int() {
  final cfg = newConfig();
  u0(cfg);
  u1(cfg);
  u2(cfg);
}

void run_string() {
  final cfg = s_newConfig();
  s_u0(cfg);
  s_u1(cfg);
  s_u2(cfg);
}
