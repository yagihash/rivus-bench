import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var count = 0;
  var inc = () {
    p('fixture.dart:7:13 func-lit');
    count++;
    t(2);
  };
  inc();
  if (d()) {
    inc();
  }
  // Each iteration of the for loop has its own i: a closure called after the loop sees its own.
  var fs = <void Function()>[];
  for (var i = 0; i < 2; i++) {
    fs.add(() {
      p('fixture.dart:19:12 func-lit');
      if (i > 0) {
        t(3);
      } else {
        t(4);
      }
    });
  }
  for (var f in fs) {
    f();
  }
  // A callback called from the SDK.
  [1, 2].forEach((x) {
    p('fixture.dart:32:18 func-lit');
    t(5);
  });
  t(9);
}
