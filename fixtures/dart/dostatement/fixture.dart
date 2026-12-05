import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  do {
    t(2);
    n++;
  } while (n < 2 && d());
  t(9);
}
