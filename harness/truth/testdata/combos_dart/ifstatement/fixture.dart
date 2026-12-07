import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart';

part 'fixture_part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

void flow_then__file() {
  p('fixture.dart:11:6 flow_then__file');
  final s = source();
  ctxFile(s);
}

void ctrl_1__file() {
  p('fixture.dart:17:6 ctrl_1__file');
  final s = source();
  ctxFileCtrl(s);
}

void flow_then__pkg() {
  p('fixture.dart:23:6 flow_then__pkg');
  final s = source();
  ctxPkg(s);
}

void ctrl_1__pkg() {
  p('fixture.dart:29:6 ctrl_1__pkg');
  final s = source();
  ctxPkgCtrl(s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_then__file': flow_then__file, 'ctrl_1__file': ctrl_1__file, 'flow_then__pkg': flow_then__pkg, 'ctrl_1__pkg': ctrl_1__pkg};
