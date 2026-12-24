import 'app.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

const intSources = 4;
const stringSources = 4;

void run_int() {
  final cfg = newConfig();
  u0(cfg);
  u1(cfg);
  u2(cfg);
  u3(cfg);
  u4(cfg);
  u5(cfg);
  u6(cfg);
  u7(cfg);
  u8(cfg);
  u9(cfg);
  u10(cfg);
  u11(cfg);
}

void run_string() {
  final cfg = s_newConfig();
  s_u0(cfg);
  s_u1(cfg);
  s_u2(cfg);
  s_u3(cfg);
  s_u4(cfg);
  s_u5(cfg);
  s_u6(cfg);
  s_u7(cfg);
  s_u8(cfg);
  s_u9(cfg);
  s_u10(cfg);
  s_u11(cfg);
}
