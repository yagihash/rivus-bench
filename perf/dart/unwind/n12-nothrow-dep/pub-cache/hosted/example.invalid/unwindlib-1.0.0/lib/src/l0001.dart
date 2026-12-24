import '../unwindlib.dart';

void level5(Builder b, int v, int a) {
  b.element(15, null);
  b.element(16, null);
  b.element(17, () => level6(b, v, a));
}

void s_level5(SBuilder b, String v, String a) {
  b.element('e15', null);
  b.element('e16', null);
  b.element('e17', () => s_level6(b, v, a));
}

void level6(Builder b, int v, int a) {
  b.element(18, null);
  b.element(19, null);
  b.element(20, () => level7(b, v, a));
}

void s_level6(SBuilder b, String v, String a) {
  b.element('e18', null);
  b.element('e19', null);
  b.element('e20', () => s_level7(b, v, a));
}

void level7(Builder b, int v, int a) {
  b.element(21, null);
  b.element(22, null);
  b.element(23, () => level8(b, v, a));
}

void s_level7(SBuilder b, String v, String a) {
  b.element('e21', null);
  b.element('e22', null);
  b.element('e23', () => s_level8(b, v, a));
}

void level8(Builder b, int v, int a) {
  b.element(24, null);
  b.element(25, null);
  b.element(26, () => level9(b, v, a));
}

void s_level8(SBuilder b, String v, String a) {
  b.element('e24', null);
  b.element('e25', null);
  b.element('e26', () => s_level9(b, v, a));
}

void level9(Builder b, int v, int a) {
  b.element(27, null);
  b.element(28, null);
  b.element(29, () => level10(b, v, a));
}

void s_level9(SBuilder b, String v, String a) {
  b.element('e27', null);
  b.element('e28', null);
  b.element('e29', () => s_level10(b, v, a));
}
