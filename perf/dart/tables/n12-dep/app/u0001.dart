import 'package:tablelib/tablelib.dart';
import 'bench.dart';

void u5(Config cfg) {
  T5Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T5Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T5Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u5(SConfig cfg) {
  ST5Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST5Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST5Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u6(Config cfg) {
  T6Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T6Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T6Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u6(SConfig cfg) {
  ST6Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST6Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST6Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u7(Config cfg) {
  T7Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T7Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T7Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u7(SConfig cfg) {
  ST7Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST7Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST7Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u8(Config cfg) {
  T8Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T8Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T8Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u8(SConfig cfg) {
  ST8Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST8Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST8Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u9(Config cfg) {
  T9Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T9Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T9Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u9(SConfig cfg) {
  ST9Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST9Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST9Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}
