import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `final x` declares a variable that is new for each element.
  final fs = <Function>[];
  for (final x in [1, 2]) {
    fs.add(() {
      p('fixture.dart:9:12 func-lit');
      t(2 + x);
    });
    if (d()) {
      t(5);
    }
  }
  for (final f in fs) {
    f();
  }
  t(9);
}
