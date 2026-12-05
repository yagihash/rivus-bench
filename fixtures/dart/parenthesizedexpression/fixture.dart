import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final x = (d() ? 1 : 2) * 3;
  t(9);
}
