import 'package:rivus_bench_rt/rt.dart';

class K {
  int m(int n) {
    p('fixture.dart:5:7 K.m');
    return n;
  }
}

int add(int n) {
  p('fixture.dart:11:5 add');
  return n;
}

void fixture() {
  p('fixture.dart:16:6 fixture');
  final f = add;
  Function.apply(f, [1]);
  dynamic d = K();
  d.m(2);
  dynamic g = (int n) {
    p('fixture.dart:23:19 fixture.<anonymous>');
    return n;
  };
  g(3);
}
final flowVariants = <String, void Function()>{};
