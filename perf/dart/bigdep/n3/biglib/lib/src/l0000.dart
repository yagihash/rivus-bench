import '../biglib.dart';

class Expr0 {
  int kind;
  int val;
  Expr0? l;
  Expr0? r;
  Expr0({this.kind = 0, this.val = 0, this.l, this.r});
}

abstract class Visitor0 {
  int lit(int v);
  int bin(int a, int b);
}

int accept0(Expr0? e, Visitor0 v) {
  if (e == null) {
    return 2;
  }
  if (e.kind == 0) {
    return v.lit(e.val);
  }
  return v.bin(accept0(e.l, v), accept0(e.r, v));
}

int pass0(int x) {
  int id(int v) => v;
  return id(x);
}

String s_pass0(String x) {
  String id(String v) => v;
  return id(x);
}

int store1(int x) {
  final st = <int>[];
  while (st.length < 2) {
    st.add(x);
  }
  return st.last;
}

String s_store1(String x) {
  final st = <String>[];
  while (st.length < 2) {
    st.add(x);
  }
  return st.last;
}
