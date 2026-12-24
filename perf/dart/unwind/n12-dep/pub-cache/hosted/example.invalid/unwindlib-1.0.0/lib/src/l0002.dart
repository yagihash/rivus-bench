import '../unwindlib.dart';

void level10(Builder b, int v, int a) {
  b.element(30, null);
  b.element(31, null);
  b.element(32, () => level11(b, v, a));
}

void s_level10(SBuilder b, String v, String a) {
  b.element('e30', null);
  b.element('e31', null);
  b.element('e32', () => s_level11(b, v, a));
}

void level11(Builder b, int v, int a) {
  b.element(33, null);
  b.element(34, null);
  b.element(v, () {
    b.cur.attr = a;
    throw Failure(b, b.cur);
  });
}

void s_level11(SBuilder b, String v, String a) {
  b.element('e33', null);
  b.element('e34', null);
  b.element(v, () {
    b.cur.attr = a;
    throw SFailure(b, b.cur);
  });
}
