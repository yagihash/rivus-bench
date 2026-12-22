import 'u0000.dart';

const intSources = 2;
const stringSources = 2;

void run_int() {
  final k0 = K0();
  final k1 = K1();
  final k2 = K2(12);
  final parts = <Part>[
    k0,
    k1,
    k2,
  ];
  k0.link(parts);
  k1.link(parts);
  k2.link(parts);
  parts[0].walk(0);
}

void run_string() {
  final k0 = S_K0();
  final k1 = S_K1();
  final k2 = S_K2('12');
  final parts = <S_Part>[
    k0,
    k1,
    k2,
  ];
  k0.link(parts);
  k1.link(parts);
  k2.link(parts);
  parts[0].walk('');
}
