import 'bench.dart';
import 'cursors.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

void drivePart0() {
  use0(C0([source(0), 1]));
  use1(C1(Node1(source(1), Node1(1))));
  use2(C2(source(2), 1));
  use3(C3([1, source(3)], 1));
  use4(C4([1, source(4)]));
  use5(C5([source(5), 1]));
  use6(C6([source(6)], [1]));
  use7(C7([1, source(7)], [1, 0]));
  use8(C8([[source(8)], [1]]));
  use9(C1(Node1(source(9), Node1(1))));
  use10(C2(source(10), 1));
  use11(C3([1, source(11)], 1));
}

void drive() {
  drivePart0();
}

void s_drivePart0() {
  s_use0(s_C0([sourceString(0), 'a']));
  s_use1(s_C1(s_Node1(sourceString(1), s_Node1('a'))));
  s_use2(s_C2(sourceString(2), 'a'));
  s_use3(s_C3(['a', sourceString(3)], 1));
  s_use4(s_C4(['a', sourceString(4)]));
  s_use5(s_C5([sourceString(5), 'a']));
  s_use6(s_C6([sourceString(6)], ['a']));
  s_use7(s_C7(['a', sourceString(7)], [1, 0]));
  s_use8(s_C8([[sourceString(8)], ['a']]));
  s_use9(s_C1(s_Node1(sourceString(9), s_Node1('a'))));
  s_use10(s_C2(sourceString(10), 'a'));
  s_use11(s_C3(['a', sourceString(11)], 1));
}

void s_drive() {
  s_drivePart0();
}
