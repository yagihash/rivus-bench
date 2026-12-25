int site0(List<Object?> pool, int b) {
  var s = 0;
  for (var j = 0; j < 1; j++) {
    s += pool[(b + j) % 3].hashCode;
  }
  return s;
}

String s_site0(List<Object?> pool, int b) {
  var s = '';
  for (var j = 0; j < 1; j++) {
    s += pool[(b + j) % 3].toString();
  }
  return s;
}
