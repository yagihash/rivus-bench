import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int n;
  for (n = 0; n < 2 && d(); n++) {
    t(2);
  }
  t(3 + n);
  t(9);
}
