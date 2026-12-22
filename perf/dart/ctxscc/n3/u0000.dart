import 'ctx.dart';

void f0(Ctx c, int n) {
  c.a4.addAll(c.w);
  c.a5.addAll(c.a4);
  c.a3.addAll(c.a2);
  if (n > 0) {
    f1(c, n - 1);
  }
}

void f1(Ctx c, int n) {
  c.a7.addAll(c.a6);
  c.a6.addAll(c.a0);
  c.a2.addAll(c.a1);
  if (n > 0) {
    f2(c, n - 1);
  }
}

void f2(Ctx c, int n) {
  c.a6.addAll(c.a5);
  c.a0.addAll(c.a3);
  c.a1.addAll(c.a0);
  if (n > 0) {
    each(1, (_) => f0(c, n - 1));
  }
}

void s_f0(S_Ctx c, int n) {
  c.a4.addAll(c.w);
  c.a5.addAll(c.a4);
  c.a3.addAll(c.a2);
  if (n > 0) {
    s_f1(c, n - 1);
  }
}

void s_f1(S_Ctx c, int n) {
  c.a7.addAll(c.a6);
  c.a6.addAll(c.a0);
  c.a2.addAll(c.a1);
  if (n > 0) {
    s_f2(c, n - 1);
  }
}

void s_f2(S_Ctx c, int n) {
  c.a6.addAll(c.a5);
  c.a0.addAll(c.a3);
  c.a1.addAll(c.a0);
  if (n > 0) {
    s_each(1, (_) => s_f0(c, n - 1));
  }
}
