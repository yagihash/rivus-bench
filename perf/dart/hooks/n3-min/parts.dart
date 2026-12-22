import 'bench.dart';
import 'hub.dart';
import 'u0000.dart';

void load0(List<int> vals) {
  vals[0] = source(0);
  vals[1] = source(1);
  vals[2] = source(2);
}

void build0(Hub h, List<Object?> objs) {
  final o0 = Obj0();
  objs[0] = o0;
  hook0(h, o0);
  final o1 = Obj1();
  objs[1] = o1;
  hook1(h, o1);
  final o2 = Obj2();
  objs[2] = o2;
  hook2(h, o2);
}

void check0(List<Object?> objs) {
  final o0 = objs[0] as Obj0;
  sink(0, o0.val);
  sink(3, o0.spare);
  final o1 = objs[1] as Obj1;
  sink(1, o1.val);
  sink(4, o1.spare);
  final o2 = objs[2] as Obj2;
  sink(2, o2.val);
  sink(5, o2.spare);
}

void s_load0(List<String> vals) {
  vals[0] = sourceString(0);
  vals[1] = sourceString(1);
  vals[2] = sourceString(2);
}

void s_build0(s_Hub h, List<Object?> objs) {
  final o0 = s_Obj0();
  objs[0] = o0;
  s_hook0(h, o0);
  final o1 = s_Obj1();
  objs[1] = o1;
  s_hook1(h, o1);
  final o2 = s_Obj2();
  objs[2] = o2;
  s_hook2(h, o2);
}

void s_check0(List<Object?> objs) {
  final o0 = objs[0] as s_Obj0;
  sinkString(0, o0.val);
  sinkString(3, o0.spare);
  final o1 = objs[1] as s_Obj1;
  sinkString(1, o1.val);
  sinkString(4, o1.spare);
  final o2 = objs[2] as s_Obj2;
  sinkString(2, o2.val);
  sinkString(5, o2.spare);
}
