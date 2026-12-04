import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

int m2() {
  p('fixture.dart:5:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:11:5 m3');
  t(3);
  return 3;
}

Future<void> fixture() async {
  p('fixture.dart:17:14 fixture');
  t(1);
  var s = Stream<int>.fromIterable([1, 2]);
  final l = [await for (var x in s)
        if (d())
          m2() + x,
    m3(),
  ];
  t(10 + l.length);
}
