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

  int get plusOne => v + 1; // @p 21-26 fixture.dart:32:11 BoxExt.plusOne
}

class Sub extends Box {}

// The on type decides which extension member a call reaches: the static type of the receiver.
extension SubExt on Sub {
  int thrice() {
    p('fixture.dart:39:7 SubExt.thrice');
    t(6);
    return v * 30;
  }

  // Only SubExt has this member: it is reachable through a receiver of static type Sub.
  int addSub(int by) {
    p('fixture.dart:46:7 SubExt.addSub');
    return v + by;
  }
}

void fixture() {
  p('fixture.dart:52:6 fixture');
  t(1);
  final b = Box();
  // The override names the extension, so its twice is read, not the class's.
  final x = BoxExt(b).twice;
  final y = BoxExt(b).plusOne;
  final w = b.add(2);
  // Same member name on two on types: the static type of the receiver picks the extension.
  final Sub s = Sub();
  final Box asBox = s;
  final p = s.thrice();
  final q = asBox.thrice();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_extension_override_getter() {
  p('fixture.dart:70:6 flow_extension_override_getter');
  final a = source();
  final u = 20;
  final b = Box();
  b.v = a;
  final r = BoxExt(b).plusOne;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:80:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Box();
  b.v = a;
  final r = BoxExt(b).plusOne;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter': flow_extension_override_getter, 'ctrl_1': ctrl_1};
