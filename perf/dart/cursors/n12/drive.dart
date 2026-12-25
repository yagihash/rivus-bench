import 'bench.dart';
import 'cursors.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

void drivePart0() {
  use0(C0([source(0), 1]));
  use1(C1(Node1(source(1), Node1(1))));
  use2(C2(source(2), 1));
  use3(C1(Node1(source(3), Node1(1))));
  use4(C2(source(4), 1));
  use5(C0([source(5), 1]));
  use6(C2(source(6), 1));
  use7(C0([source(7), 1]));
  use8(C1(Node1(source(8), Node1(1))));
  use9(C0([source(9), 1]));
  use10(C1(Node1(source(10), Node1(1))));
  use11(C2(source(11), 1));
}

void drive() {
  drivePart0();
}

void s_drivePart0() {
  s_use0(s_C0([sourceString(0), 'a']));
  s_use1(s_C1(s_Node1(sourceString(1), s_Node1('a'))));
  s_use2(s_C2(sourceString(2), 'a'));
  s_use3(s_C1(s_Node1(sourceString(3), s_Node1('a'))));
  s_use4(s_C2(sourceString(4), 'a'));
  s_use5(s_C0([sourceString(5), 'a']));
  s_use6(s_C2(sourceString(6), 'a'));
  s_use7(s_C0([sourceString(7), 'a']));
  s_use8(s_C1(s_Node1(sourceString(8), s_Node1('a'))));
  s_use9(s_C0([sourceString(9), 'a']));
  s_use10(s_C1(s_Node1(sourceString(10), s_Node1('a'))));
  s_use11(s_C2(sourceString(11), 'a'));
}

void s_drive() {
  s_drivePart0();
}
