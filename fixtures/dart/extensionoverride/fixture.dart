import 'package:rivus_bench_rt/rt.dart';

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

class Eoflow_extension_override_getter {
  int v = 0;
}

extension EoExtflow_extension_override_getter on Eoflow_extension_override_getter {
  int get peek {
    p('fixture.dart:75:11 EoExtflow_extension_override_getter.peek');
    return v;
  }
}

void flow_extension_override_getter() {
  p('fixture.dart:81:6 flow_extension_override_getter');
  final a = source();
  final u = 20;
  final b = Eoflow_extension_override_getter();
  b.v = a;
  final r = EoExtflow_extension_override_getter(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter_string {
  String v = "";
}

extension EoExtflow_extension_override_getter_string on Eoflow_extension_override_getter_string {
  String get peek {
    p('fixture.dart:96:14 EoExtflow_extension_override_getter_string.peek');
    return v;
  }
}

void flow_extension_override_getter_string() {
  p('fixture.dart:102:6 flow_extension_override_getter_string');
  final a = sourceString();
  final u = "c20";
  final b = Eoflow_extension_override_getter_string();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string(b).peek;
  sinkString(r);
}

class Eoctrl_1 {
  int v = 0;
}

extension EoExtctrl_1 on Eoctrl_1 {
  int get peek {
    p('fixture.dart:117:11 EoExtctrl_1.peek');
    return v;
  }
}

void ctrl_1() {
  p('fixture.dart:123:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Eoctrl_1();
  b.v = a;
  final r = EoExtctrl_1(b).peek;
  sink(r);
}

class Eoctrl_2 {
  String v = "";
}

extension EoExtctrl_2 on Eoctrl_2 {
  String get peek {
    p('fixture.dart:138:14 EoExtctrl_2.peek');
    return v;
  }
}

void ctrl_2() {
  p('fixture.dart:144:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final b = Eoctrl_2();
  b.v = a;
  final r = EoExtctrl_2(b).peek;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter': flow_extension_override_getter, 'flow_extension_override_getter_string': flow_extension_override_getter_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
