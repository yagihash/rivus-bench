import 'ctx.dart';
import 'u0001.dart';

void f0(Ctx c, int n) {
  c.a4.addAll(c.w);
  if (n > 0) {
    f1(c, n - 1);
  }
}

void f1(Ctx c, int n) {
  c.a7.addAll(c.a6);
  if (n > 0) {
    each(1, (_) => f2(c, n - 1));
  }
}

void f2(Ctx c, int n) {
  c.a6.addAll(c.a5);
  if (n > 0) {
    f3(c, n - 1);
  }
}

void f3(Ctx c, int n) {
  c.a5.addAll(c.a4);
  if (n > 0) {
    each(1, (_) => f4(c, n - 1));
  }
}

void f4(Ctx c, int n) {
  c.a6.addAll(c.a0);
  if (n > 0) {
    f5(c, n - 1);
  }
}

void s_f0(S_Ctx c, int n) {
  c.a4.addAll(c.w);
  if (n > 0) {
    s_f1(c, n - 1);
  }
}

void s_f1(S_Ctx c, int n) {
  c.a7.addAll(c.a6);
  if (n > 0) {
    s_each(1, (_) => s_f2(c, n - 1));
  }
}

void s_f2(S_Ctx c, int n) {
  c.a6.addAll(c.a5);
  if (n > 0) {
    s_f3(c, n - 1);
  }
}

void s_f3(S_Ctx c, int n) {
  c.a5.addAll(c.a4);
  if (n > 0) {
    s_each(1, (_) => s_f4(c, n - 1));
  }
}

void s_f4(S_Ctx c, int n) {
  c.a6.addAll(c.a0);
  if (n > 0) {
    s_f5(c, n - 1);
  }
}
