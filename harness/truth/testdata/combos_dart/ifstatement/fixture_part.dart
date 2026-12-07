part of 'fixture.dart';

void ctxFile(int src) {
  p('fixture_part.dart:3:6 ctxFile');
  var x = 20;
  if (d()) {
    x = src;
  }
  sink(x);
}

void ctxFileCtrl(int src) {
  p('fixture_part.dart:12:6 ctxFileCtrl');
  var x = 20;
  if (d()) {
    x = 10;
  }
  sink(x);
}
