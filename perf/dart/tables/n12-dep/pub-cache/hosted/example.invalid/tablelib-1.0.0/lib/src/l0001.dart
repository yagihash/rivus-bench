import '../tablelib.dart';

class T5 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T5Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t5', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t6')]);
  }
}

class T5Create {
  T5Create(this.cfg);
  final Config cfg;
  final T5Mutation m = T5Mutation();

  T5Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T5Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T5Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T5Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T5 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T5()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T5;
  }
}

class T5Update {
  T5Update(this.cfg);
  final Config cfg;
  final T5Mutation m = T5Mutation();

  T5Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T5Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T5Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T5Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T5Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T5 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T5()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T5;
  }
}

class T5Query {
  T5Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T5Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T5 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T5()..assign(s.fields);
    }

    final s = Spec('t5', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t6')]);
    return withInters(run, cfg.inters)(s) as T5;
  }
}

class ST5 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST5Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t5', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t6')]);
  }
}

class ST5Create {
  ST5Create(this.cfg);
  final SConfig cfg;
  final ST5Mutation m = ST5Mutation();

  ST5Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST5Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST5Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST5Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST5 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST5()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST5;
  }
}

class ST5Update {
  ST5Update(this.cfg);
  final SConfig cfg;
  final ST5Mutation m = ST5Mutation();

  ST5Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST5Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST5Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST5Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST5Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST5 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST5()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST5;
  }
}

class ST5Query {
  ST5Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST5Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST5 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST5()..assign(s.fields);
    }

    final s = SSpec('t5', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t6')]);
    return s_withInters(run, cfg.inters)(s) as ST5;
  }
}

class T6 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T6Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t6', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t7')]);
  }
}

class T6Create {
  T6Create(this.cfg);
  final Config cfg;
  final T6Mutation m = T6Mutation();

  T6Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T6Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T6Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T6Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T6 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T6()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T6;
  }
}

class T6Update {
  T6Update(this.cfg);
  final Config cfg;
  final T6Mutation m = T6Mutation();

  T6Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T6Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T6Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T6Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T6Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T6 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T6()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T6;
  }
}

class T6Query {
  T6Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T6Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T6 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T6()..assign(s.fields);
    }

    final s = Spec('t6', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t7')]);
    return withInters(run, cfg.inters)(s) as T6;
  }
}

class ST6 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST6Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t6', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t7')]);
  }
}

class ST6Create {
  ST6Create(this.cfg);
  final SConfig cfg;
  final ST6Mutation m = ST6Mutation();

  ST6Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST6Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST6Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST6Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST6 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST6()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST6;
  }
}

class ST6Update {
  ST6Update(this.cfg);
  final SConfig cfg;
  final ST6Mutation m = ST6Mutation();

  ST6Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST6Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST6Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST6Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST6Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST6 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST6()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST6;
  }
}

class ST6Query {
  ST6Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST6Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST6 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST6()..assign(s.fields);
    }

    final s = SSpec('t6', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t7')]);
    return s_withInters(run, cfg.inters)(s) as ST6;
  }
}

class T7 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T7Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t7', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t8')]);
  }
}

class T7Create {
  T7Create(this.cfg);
  final Config cfg;
  final T7Mutation m = T7Mutation();

  T7Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T7Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T7Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T7Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T7 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T7()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T7;
  }
}

class T7Update {
  T7Update(this.cfg);
  final Config cfg;
  final T7Mutation m = T7Mutation();

  T7Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T7Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T7Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T7Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T7Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T7 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T7()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T7;
  }
}

class T7Query {
  T7Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T7Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T7 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T7()..assign(s.fields);
    }

    final s = Spec('t7', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t8')]);
    return withInters(run, cfg.inters)(s) as T7;
  }
}

class ST7 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST7Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t7', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t8')]);
  }
}

class ST7Create {
  ST7Create(this.cfg);
  final SConfig cfg;
  final ST7Mutation m = ST7Mutation();

  ST7Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST7Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST7Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST7Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST7 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST7()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST7;
  }
}

class ST7Update {
  ST7Update(this.cfg);
  final SConfig cfg;
  final ST7Mutation m = ST7Mutation();

  ST7Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST7Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST7Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST7Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST7Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST7 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST7()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST7;
  }
}

class ST7Query {
  ST7Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST7Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST7 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST7()..assign(s.fields);
    }

    final s = SSpec('t7', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t8')]);
    return s_withInters(run, cfg.inters)(s) as ST7;
  }
}

class T8 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T8Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t8', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t9')]);
  }
}

class T8Create {
  T8Create(this.cfg);
  final Config cfg;
  final T8Mutation m = T8Mutation();

  T8Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T8Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T8Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T8Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T8 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T8()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T8;
  }
}

class T8Update {
  T8Update(this.cfg);
  final Config cfg;
  final T8Mutation m = T8Mutation();

  T8Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T8Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T8Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T8Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T8Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T8 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T8()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T8;
  }
}

class T8Query {
  T8Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T8Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T8 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T8()..assign(s.fields);
    }

    final s = Spec('t8', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t9')]);
    return withInters(run, cfg.inters)(s) as T8;
  }
}

class ST8 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST8Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t8', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t9')]);
  }
}

class ST8Create {
  ST8Create(this.cfg);
  final SConfig cfg;
  final ST8Mutation m = ST8Mutation();

  ST8Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST8Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST8Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST8Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST8 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST8()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST8;
  }
}

class ST8Update {
  ST8Update(this.cfg);
  final SConfig cfg;
  final ST8Mutation m = ST8Mutation();

  ST8Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST8Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST8Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST8Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST8Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST8 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST8()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST8;
  }
}

class ST8Query {
  ST8Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST8Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST8 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST8()..assign(s.fields);
    }

    final s = SSpec('t8', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t9')]);
    return s_withInters(run, cfg.inters)(s) as ST8;
  }
}

class T9 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T9Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t9', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t10')]);
  }
}

class T9Create {
  T9Create(this.cfg);
  final Config cfg;
  final T9Mutation m = T9Mutation();

  T9Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T9Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T9Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T9Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T9 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T9()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T9;
  }
}

class T9Update {
  T9Update(this.cfg);
  final Config cfg;
  final T9Mutation m = T9Mutation();

  T9Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T9Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T9Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T9Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T9Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T9 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T9()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T9;
  }
}

class T9Query {
  T9Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T9Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T9 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T9()..assign(s.fields);
    }

    final s = Spec('t9', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t10')]);
    return withInters(run, cfg.inters)(s) as T9;
  }
}

class ST9 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST9Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t9', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t10')]);
  }
}

class ST9Create {
  ST9Create(this.cfg);
  final SConfig cfg;
  final ST9Mutation m = ST9Mutation();

  ST9Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST9Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST9Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST9Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST9 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST9()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST9;
  }
}

class ST9Update {
  ST9Update(this.cfg);
  final SConfig cfg;
  final ST9Mutation m = ST9Mutation();

  ST9Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST9Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST9Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST9Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST9Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST9 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST9()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST9;
  }
}

class ST9Query {
  ST9Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST9Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST9 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST9()..assign(s.fields);
    }

    final s = SSpec('t9', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t10')]);
    return s_withInters(run, cfg.inters)(s) as ST9;
  }
}
