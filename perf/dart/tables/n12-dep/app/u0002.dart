import 'package:tablelib/tablelib.dart';
import 'bench.dart';

void u10(Config cfg) {
  T10Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T10Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T10Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u10(SConfig cfg) {
  ST10Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST10Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST10Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u11(Config cfg) {
  T11Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T11Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T11Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u11(SConfig cfg) {
  ST11Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST11Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST11Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}
