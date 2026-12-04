import '../../../harness/rt/dart/rt.dart';

class Box {
  int v = 1;

  // An instance getter wins over an extension member of the same name.
  int get twice {
    p('fixture.dart:7:11 Box.twice');
    t(2);
    return v * 2;
  }
}

extension BoxExt on Box {
  int get twice {
    p('fixture.dart:15:11 BoxExt.twice');
    t(3);
    return v * 3;
  }

  int thrice() {
    p('fixture.dart:21:7 BoxExt.thrice');
    t(4);
    return v * 3;
  }

  int add(int by) {
    p('fixture.dart:27:7 BoxExt.add');
    return v + by;
  }

  int get plusOne => (p('fixture.dart:32:11 BoxExt.plusOne'), v + 1).$2;
}

void fixture() {
  p('fixture.dart:35:6 fixture');
  t(1);
  final b = Box();
  // The override names the extension, so its twice is read, not the class's.
  final x = BoxExt(b).twice;
  final y = BoxExt(b).plusOne;
  final w = b.add(2);
  t(9);
}
