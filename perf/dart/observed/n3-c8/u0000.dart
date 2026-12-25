import 'bench.dart';
import 'observed.dart';

class Formula0 extends Item implements Follower {
  Formula0(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula1 extends Item implements Follower {
  Formula1(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula2 extends Item implements Follower {
  Formula2(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula3 extends Item implements Follower {
  Formula3(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula4 extends Item implements Follower {
  Formula4(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula5 extends Item implements Follower {
  Formula5(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula6 extends Item implements Follower {
  Formula6(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula7 extends Item implements Follower {
  Formula7(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column0() {
  final base = Item(0);
  final step0 = Formula0(base);
  base.follow(step0);
  final step1 = Formula1(step0);
  step0.follow(step1);
  final step2 = Formula2(step1);
  step1.follow(step2);
  final step3 = Formula3(step2);
  step2.follow(step3);
  final step4 = Formula4(step3);
  step3.follow(step4);
  final step5 = Formula5(step4);
  step4.follow(step5);
  final step6 = Formula6(step5);
  step5.follow(step6);
  final step7 = Formula7(step6);
  step6.follow(step7);
  step7.follow(Watch(step7, (v) => sink(0, v)));
  base.value = source(0);
}

class s_Formula0 extends s_Item implements s_Follower {
  s_Formula0(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula1 extends s_Item implements s_Follower {
  s_Formula1(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula2 extends s_Item implements s_Follower {
  s_Formula2(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula3 extends s_Item implements s_Follower {
  s_Formula3(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula4 extends s_Item implements s_Follower {
  s_Formula4(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula5 extends s_Item implements s_Follower {
  s_Formula5(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula6 extends s_Item implements s_Follower {
  s_Formula6(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula7 extends s_Item implements s_Follower {
  s_Formula7(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column0() {
  final base = s_Item('');
  final step0 = s_Formula0(base);
  base.follow(step0);
  final step1 = s_Formula1(step0);
  step0.follow(step1);
  final step2 = s_Formula2(step1);
  step1.follow(step2);
  final step3 = s_Formula3(step2);
  step2.follow(step3);
  final step4 = s_Formula4(step3);
  step3.follow(step4);
  final step5 = s_Formula5(step4);
  step4.follow(step5);
  final step6 = s_Formula6(step5);
  step5.follow(step6);
  final step7 = s_Formula7(step6);
  step6.follow(step7);
  step7.follow(s_Watch(step7, (v) => sinkString(0, v)));
  base.value = sourceString(0);
}

class Formula8 extends Item implements Follower {
  Formula8(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula9 extends Item implements Follower {
  Formula9(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula10 extends Item implements Follower {
  Formula10(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula11 extends Item implements Follower {
  Formula11(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula12 extends Item implements Follower {
  Formula12(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula13 extends Item implements Follower {
  Formula13(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula14 extends Item implements Follower {
  Formula14(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula15 extends Item implements Follower {
  Formula15(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column1() {
  final base = Item(0);
  final step0 = Formula8(base);
  base.follow(step0);
  final step1 = Formula9(step0);
  step0.follow(step1);
  final step2 = Formula10(step1);
  step1.follow(step2);
  final step3 = Formula11(step2);
  step2.follow(step3);
  final step4 = Formula12(step3);
  step3.follow(step4);
  final step5 = Formula13(step4);
  step4.follow(step5);
  final step6 = Formula14(step5);
  step5.follow(step6);
  final step7 = Formula15(step6);
  step6.follow(step7);
  step7.follow(Watch(step7, (v) => sink(1, v)));
  base.value = source(1);
}

class s_Formula8 extends s_Item implements s_Follower {
  s_Formula8(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula9 extends s_Item implements s_Follower {
  s_Formula9(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula10 extends s_Item implements s_Follower {
  s_Formula10(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula11 extends s_Item implements s_Follower {
  s_Formula11(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula12 extends s_Item implements s_Follower {
  s_Formula12(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula13 extends s_Item implements s_Follower {
  s_Formula13(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula14 extends s_Item implements s_Follower {
  s_Formula14(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula15 extends s_Item implements s_Follower {
  s_Formula15(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column1() {
  final base = s_Item('');
  final step0 = s_Formula8(base);
  base.follow(step0);
  final step1 = s_Formula9(step0);
  step0.follow(step1);
  final step2 = s_Formula10(step1);
  step1.follow(step2);
  final step3 = s_Formula11(step2);
  step2.follow(step3);
  final step4 = s_Formula12(step3);
  step3.follow(step4);
  final step5 = s_Formula13(step4);
  step4.follow(step5);
  final step6 = s_Formula14(step5);
  step5.follow(step6);
  final step7 = s_Formula15(step6);
  step6.follow(step7);
  step7.follow(s_Watch(step7, (v) => sinkString(1, v)));
  base.value = sourceString(1);
}

class Formula16 extends Item implements Follower {
  Formula16(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula17 extends Item implements Follower {
  Formula17(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula18 extends Item implements Follower {
  Formula18(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula19 extends Item implements Follower {
  Formula19(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula20 extends Item implements Follower {
  Formula20(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula21 extends Item implements Follower {
  Formula21(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula22 extends Item implements Follower {
  Formula22(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class Formula23 extends Item implements Follower {
  Formula23(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column2() {
  final base = Item(0);
  final step0 = Formula16(base);
  base.follow(step0);
  final step1 = Formula17(step0);
  step0.follow(step1);
  final step2 = Formula18(step1);
  step1.follow(step2);
  final step3 = Formula19(step2);
  step2.follow(step3);
  final step4 = Formula20(step3);
  step3.follow(step4);
  final step5 = Formula21(step4);
  step4.follow(step5);
  final step6 = Formula22(step5);
  step5.follow(step6);
  final step7 = Formula23(step6);
  step6.follow(step7);
  step7.follow(Watch(step7, (v) => sink(2, v)));
  base.value = source(2);
}

class s_Formula16 extends s_Item implements s_Follower {
  s_Formula16(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula17 extends s_Item implements s_Follower {
  s_Formula17(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula18 extends s_Item implements s_Follower {
  s_Formula18(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula19 extends s_Item implements s_Follower {
  s_Formula19(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula20 extends s_Item implements s_Follower {
  s_Formula20(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula21 extends s_Item implements s_Follower {
  s_Formula21(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula22 extends s_Item implements s_Follower {
  s_Formula22(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

class s_Formula23 extends s_Item implements s_Follower {
  s_Formula23(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column2() {
  final base = s_Item('');
  final step0 = s_Formula16(base);
  base.follow(step0);
  final step1 = s_Formula17(step0);
  step0.follow(step1);
  final step2 = s_Formula18(step1);
  step1.follow(step2);
  final step3 = s_Formula19(step2);
  step2.follow(step3);
  final step4 = s_Formula20(step3);
  step3.follow(step4);
  final step5 = s_Formula21(step4);
  step4.follow(step5);
  final step6 = s_Formula22(step5);
  step5.follow(step6);
  final step7 = s_Formula23(step6);
  step6.follow(step7);
  step7.follow(s_Watch(step7, (v) => sinkString(2, v)));
  base.value = sourceString(2);
}
