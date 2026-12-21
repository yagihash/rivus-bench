class W0 {
  int a0 = 0;
  int a1 = 0;
}

W0 new_wide() => W0();

W0 set_0(W0 w, int v) {
  w.a0 = v;
  return w;
}

int get_0(W0 w) => w.a0;

W0 set_1(W0 w, int v) {
  w.a1 = v;
  return w;
}

int get_1(W0 w) => w.a1;

W0 hop0(W0 w) => w;

class s_W0 {
  String a0 = '';
  String a1 = '';
}

s_W0 s_new_wide() => s_W0();

s_W0 s_set_0(s_W0 w, String v) {
  w.a0 = v;
  return w;
}

String s_get_0(s_W0 w) => w.a0;

s_W0 s_set_1(s_W0 w, String v) {
  w.a1 = v;
  return w;
}

String s_get_1(s_W0 w) => w.a1;

s_W0 s_hop0(s_W0 w) => w;
