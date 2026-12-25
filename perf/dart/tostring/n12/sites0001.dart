int site5(List<Object?> pool, int b) {
  var s = 0;
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].hashCode;
  }
  return s;
}

String s_site5(List<Object?> pool, int b) {
  var s = '';
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].toString();
  }
  return s;
}

int site6(List<Object?> pool, int b) {
  var s = 0;
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].hashCode;
  }
  return s;
}

String s_site6(List<Object?> pool, int b) {
  var s = '';
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].toString();
  }
  return s;
}

int site7(List<Object?> pool, int b) {
  var s = 0;
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].hashCode;
  }
  return s;
}

String s_site7(List<Object?> pool, int b) {
  var s = '';
  for (var j = 0; j < 2; j++) {
    s += pool[(b + j) % 12].toString();
  }
  return s;
}
