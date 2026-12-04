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

// An extension type is its representation at run time; its members are chosen by the static type.
extension type Meters(int n) implements int {
  int doubled() {
    p('fixture.dart:37:7 Meters.doubled');
    t(5);
    return n * 2;
  }
}

void fixture() {
  p('fixture.dart:44:6 fixture');
  t(1);
  final b = Box();
  // The instance twice wins; thrice() and plusOne are found in the extension.
  final x = b.twice;
  final y = d() ? b.thrice() : b.plusOne;
  final w = b.add(2);
  final m = Meters(2);
  final z = m.doubled();
  t(9);
}
