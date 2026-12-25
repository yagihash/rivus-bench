import 'bench.dart';
import 'cursors.dart';
import 'u0000.dart';

void drivePart0() {
  use0(C0([source(0), 1]));
  use1(C1(Node1(source(1), Node1(1))));
  use2(C2(source(2), 1));
}

void drive() {
  drivePart0();
}

void s_drivePart0() {
  s_use0(s_C0([sourceString(0), 'a']));
  s_use1(s_C1(s_Node1(sourceString(1), s_Node1('a'))));
  s_use2(s_C2(sourceString(2), 'a'));
}

void s_drive() {
  s_drivePart0();
}
